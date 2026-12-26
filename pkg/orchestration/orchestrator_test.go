package orchestration

import (
	"testing"
	"time"

	"github.com/rahmankhanjohn/vm2osp/pkg/conversion"
	"github.com/rahmankhanjohn/vm2osp/pkg/openstack"
	"github.com/rahmankhanjohn/vm2osp/pkg/vm2osp"
)

func TestNewMigrator(t *testing.T) {
	c := conversion.NewConverter("/usr/bin/qemu-img", "")
	m := NewMigrator(nil, c, nil)
	if m == nil {
		t.Fatal("expected non-nil migrator")
	}
	if len(m.jobs) != 0 {
		t.Error("expected empty jobs map")
	}
	if len(m.activeJobs) != 0 {
		t.Error("expected empty active jobs map")
	}
}

func TestEstimateCost(t *testing.T) {
	vm := vm2osp.VM{
		CPUs:     4,
		MemoryMB: 8192,
		Disks: []vm2osp.Disk{
			{SizeGB: 100},
			{SizeGB: 50},
		},
	}
	target := vm2osp.Target{Region: "RegionOne"}

	cost := EstimateCost(vm, target, "m1.medium")

	// baseCost = 4*0.05 + 8192*0.001 + 150*0.05 = 0.2 + 8.192 + 7.5 = 15.892
	// regionMultiplier = 1.0
	// total = 15.892
	expected := 4*0.05 + 8192*0.001 + 150*0.05
	if cost != expected {
		t.Errorf("expected cost %f, got %f", expected, cost)
	}
}

func TestEstimateCostRegionMultiplier(t *testing.T) {
	vm := vm2osp.VM{CPUs: 2, MemoryMB: 4096}

	regionOne := vm2osp.Target{Region: "RegionOne"}
	eu := vm2osp.Target{Region: "eu-central-1"}
	ap := vm2osp.Target{Region: "ap-southeast-1"}

	costRegionOne := EstimateCost(vm, regionOne, "m1.small")
	costEU := EstimateCost(vm, eu, "m1.small")
	costAP := EstimateCost(vm, ap, "m1.small")

	if costEU <= costRegionOne {
		t.Error("expected EU region to cost more than RegionOne")
	}
	if costAP <= costEU {
		t.Error("expected AP region to cost more than EU")
	}
}

func TestMigratorJobLifecycle(t *testing.T) {
	c := conversion.NewConverter("/usr/bin/qemu-img", "")
	m := NewMigrator(nil, c, nil)

	vm := vm2osp.VM{
		ID:        "vm-1",
		Name:      "test-vm",
		UUID:      "vm-1",
		OSType:    "linux",
		Status:    vm2osp.VMStatusPending,
		CreatedAt: time.Now(),
	}
	target := vm2osp.Target{
		ID:     "openstack-1",
		Name:   "OpenStack",
		Region: "RegionOne",
	}
	opts := vm2osp.MigrationOptions{
		Flavor:    "m1.small",
		NetworkID: "net-1",
	}

	// MigrateVM with nil OpenStack client should still complete (simulated migration)
	job, err := m.MigrateVM(vm, target, opts)
	if err != nil {
		t.Fatalf("MigrateVM returned error: %v", err)
	}
	if job == nil {
		t.Error("expected non-nil job")
	}
	if job.Status != vm2osp.JobStatusCompleted {
		t.Errorf("expected job status completed, got %s", job.Status)
	}
	if job.InstanceID != "" {
		t.Errorf("expected empty instance ID (no OpenStack client), got %s", job.InstanceID)
	}

	// GetJobStatus should return the job
	gotJob, ok := m.GetJobStatus(job.ID)
	if !ok {
		t.Error("expected job to be findable by ID")
	}
	if gotJob.ID != job.ID {
		t.Errorf("expected job ID %s, got %s", job.ID, gotJob.ID)
	}

	// ListJobs should include the job
	jobs := m.ListJobs()
	if len(jobs) == 0 {
		t.Error("expected at least one job")
	}
}

func TestOpenStackClientTypes(t *testing.T) {
	img := openstack.ImageInfo{
		ID:         "img-1",
		Name:       "ubuntu",
		Status:     "active",
		Size:       1024,
		DiskFormat: "qcow2",
	}
	if img.ID != "img-1" {
		t.Errorf("expected ID img-1, got %s", img.ID)
	}

	vol := openstack.VolumeInfo{
		ID:               "vol-1",
		Name:             "boot",
		Status:           "available",
		Size:             50,
		AvailabilityZone: "nova",
	}
	if vol.Size != 50 {
		t.Errorf("expected size 50, got %d", vol.Size)
	}

	srv := openstack.ServerInfo{
		ID:       "srv-1",
		Name:     "web",
		Status:   "ACTIVE",
		Flavor:   "m1.small",
		Networks: []string{"net-1"},
	}
	if len(srv.Networks) != 1 {
		t.Errorf("expected 1 network, got %d", len(srv.Networks))
	}
}
