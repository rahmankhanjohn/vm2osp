package orchestration

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rahmankhanjohn/vm2osp/pkg/conversion"
	"github.com/rahmankhanjohn/vm2osp/pkg/openstack"
	"github.com/rahmankhanjohn/vm2osp/pkg/vm2osp"
)

// Migrator orchestrates VM migration to OpenStack.
type Migrator struct {
	discoverer vm2osp.Discoverer
	converter  *conversion.Converter
	openstack  *openstack.Client
	jobs       map[string]*vm2osp.MigrationJob
	jobsMu     sync.RWMutex
	activeJobs map[string]context.CancelFunc
}

// NewMigrator creates a new migrator instance.
func NewMigrator(discoverer vm2osp.Discoverer, converter *conversion.Converter, client *openstack.Client) *Migrator {
	return &Migrator{
		discoverer: discoverer,
		converter:  converter,
		openstack:  client,
		jobs:       make(map[string]*vm2osp.MigrationJob),
		activeJobs: make(map[string]context.CancelFunc),
	}
}

// DiscoverVMs discovers VMs from the source hypervisor.
func (m *Migrator) DiscoverVMs() ([]vm2osp.VM, error) {
	return m.discoverer.DiscoverVMs()
}

// MigrateVM migrates a VM to OpenStack.
func (m *Migrator) MigrateVM(vm vm2osp.VM, target vm2osp.Target, opts vm2osp.MigrationOptions) (*vm2osp.MigrationJob, error) {
	jobID := fmt.Sprintf("migrate-%s-%d", vm.UUID, time.Now().Unix())

	job := &vm2osp.MigrationJob{
		ID:          jobID,
		VMID:        vm.UUID,
		Status:      vm2osp.JobStatusRunning,
		StartedAt:   time.Now(),
		Progress:    0,
		CurrentStep: "Starting migration",
	}

	// The job pointer is shared with GetJobStatus/ListJobs readers, so every
	// mutation below happens under the manager's mutex.
	m.jobsMu.Lock()
	m.jobs[jobID] = job
	m.jobsMu.Unlock()

	update := func(fn func(j *vm2osp.MigrationJob)) {
		m.jobsMu.Lock()
		fn(job)
		m.jobsMu.Unlock()
	}

	// Step 1: Convert disk images
	update(func(j *vm2osp.MigrationJob) {
		j.CurrentStep = "Converting disk images"
		j.Progress = 10
	})

	var imageID string
	for i, disk := range vm.Disks {
		update(func(j *vm2osp.MigrationJob) {
			j.CurrentStep = fmt.Sprintf("Converting disk %d/%d: %s", i+1, len(vm.Disks), disk.Device)
		})

		targetPath := fmt.Sprintf("/tmp/vm2osp/converted/%s-%s.qcow2", vm.UUID, disk.Device)

		if err := m.converter.ConvertDisk(disk.Path, targetPath); err != nil {
			update(func(j *vm2osp.MigrationJob) {
				j.Status = vm2osp.JobStatusFailed
				j.Error = fmt.Sprintf("failed to convert disk %s: %v", disk.Device, err)
				j.CompletedAt = time.Now()
			})
			return job, fmt.Errorf("failed to convert disk: %w", err)
		}

		// Inject drivers for Windows
		if vm.OSType == "windows" && opts.ConvertDrivers {
			update(func(j *vm2osp.MigrationJob) {
				j.CurrentStep = fmt.Sprintf("Injecting virtio drivers into %s", disk.Device)
			})
			if err := m.converter.InjectDrivers(targetPath, vm.OSType); err != nil {
				update(func(j *vm2osp.MigrationJob) {
					j.Status = vm2osp.JobStatusFailed
					j.Error = fmt.Sprintf("failed to inject drivers: %v", err)
					j.CompletedAt = time.Now()
				})
				return job, fmt.Errorf("failed to inject drivers: %w", err)
			}
		}

		// Inject network config
		if opts.InjectNetwork && len(vm.Networks) > 0 {
			update(func(j *vm2osp.MigrationJob) {
				j.CurrentStep = fmt.Sprintf("Injecting network config into %s", disk.Device)
			})
			if err := m.converter.InjectNetwork(targetPath, vm.Networks[0].Device); err != nil {
				update(func(j *vm2osp.MigrationJob) {
					j.Status = vm2osp.JobStatusFailed
					j.Error = fmt.Sprintf("failed to inject network: %v", err)
					j.CompletedAt = time.Now()
				})
				return job, fmt.Errorf("failed to inject network: %w", err)
			}
		}

		imageID = targetPath
	}

	// Step 2: Upload image to Glance
	update(func(j *vm2osp.MigrationJob) {
		j.CurrentStep = "Uploading image to OpenStack Glance"
		j.Progress = 50
	})

	if m.openstack != nil && len(vm.Disks) > 0 {
		bootDisk := vm.Disks[0]
		imageInfo, err := m.openstack.UploadImage(context.Background(), vm.Name, nil, bootDisk.Format)
		if err != nil {
			update(func(j *vm2osp.MigrationJob) {
				j.Status = vm2osp.JobStatusFailed
				j.Error = fmt.Sprintf("failed to upload image: %v", err)
				j.CompletedAt = time.Now()
			})
			return job, fmt.Errorf("failed to upload image: %w", err)
		}
		imageID = imageInfo.ID
	}

	// Step 3: Create instance on OpenStack
	update(func(j *vm2osp.MigrationJob) {
		j.CurrentStep = "Creating instance on OpenStack"
		j.Progress = 80
	})

	var instanceID *openstack.ServerInfo
	if m.openstack != nil {
		srv, err := m.openstack.CreateServer(context.Background(), vm.Name, opts.Flavor, imageID, []string{opts.NetworkID})
		if err != nil {
			update(func(j *vm2osp.MigrationJob) {
				j.Status = vm2osp.JobStatusFailed
				j.Error = fmt.Sprintf("failed to create instance: %v", err)
				j.CompletedAt = time.Now()
			})
			return job, fmt.Errorf("failed to create instance: %w", err)
		}
		instanceID = srv
	}

	update(func(j *vm2osp.MigrationJob) {
		j.Status = vm2osp.JobStatusCompleted
		j.Progress = 100
		j.CompletedAt = time.Now()
	})

	return &vm2osp.MigrationJob{
		ID:          job.ID,
		VMID:        vm.UUID,
		Status:      vm2osp.JobStatusCompleted,
		StartedAt:   job.StartedAt,
		CompletedAt: job.CompletedAt,
		Progress:    100,
		CurrentStep: "Migration complete",
		InstanceID:  instanceIDPtr(instanceID),
		ImageID:     imageID,
	}, nil
}

// GetJobStatus returns the status of a migration job.
func (m *Migrator) GetJobStatus(jobID string) (*vm2osp.MigrationJob, bool) {
	m.jobsMu.RLock()
	defer m.jobsMu.RUnlock()
	job, ok := m.jobs[jobID]
	return job, ok
}

// ListJobs returns all migration jobs.
func (m *Migrator) ListJobs() []*vm2osp.MigrationJob {
	m.jobsMu.RLock()
	defer m.jobsMu.RUnlock()

	jobs := make([]*vm2osp.MigrationJob, 0, len(m.jobs))
	for _, job := range m.jobs {
		jobs = append(jobs, job)
	}
	return jobs
}

// EstimateCost estimates the cost of migrating a VM.
func EstimateCost(vm vm2osp.VM, target vm2osp.Target, flavor string) float64 {
	baseCost := float64(vm.CPUs)*0.05 + float64(vm.MemoryMB)*0.001

	diskGB := 0
	for _, d := range vm.Disks {
		diskGB += d.SizeGB
	}
	baseCost += float64(diskGB) * 0.05

	regionMultiplier := 1.0
	switch target.Region {
	case "RegionOne":
		regionMultiplier = 1.0
	case "eu-central-1":
		regionMultiplier = 1.1
	case "ap-southeast-1":
		regionMultiplier = 1.2
	}

	return baseCost * regionMultiplier
}

// instanceIDPtr returns the ID from a ServerInfo pointer, or empty string if nil.
func instanceIDPtr(s *openstack.ServerInfo) string {
	if s == nil {
		return ""
	}
	return s.ID
}
