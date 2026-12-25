package vm2osp

import (
	"time"
)

// VM represents a source virtual machine to be migrated.
type VM struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Source         string            `json:"source"` // vmware, kvm, hyperv
	SourceID       string            `json:"source_id"` // UUID on source hypervisor
	UUID           string            `json:"uuid"`        // VM UUID
	CPUs           int               `json:"cpus"`
	MemoryMB       int               `json:"memory_mb"`
	Disks          []Disk            `json:"disks"`
	Networks       []Network         `json:"networks"`
	OSType         string            `json:"os_type"` // windows, linux, unknown
	OSVersion      string            `json:"os_version"`
	Status         VMStatus          `json:"status"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// Disk represents a virtual disk attached to a VM.
type Disk struct {
	Device     string `json:"device"`     // e.g., /dev/sda, C:
	SizeGB     int    `json:"size_gb"`
	Format     string `json:"format"`     // vmdk, vhdx, qcow2, raw
	Path       string `json:"path"`       // Path on source hypervisor
	Controller string `json:"controller"` // ide, scsi, virtio
	Bootable   bool   `json:"bootable"`
}

// Network represents a network interface on the VM.
type Network struct {
	Device      string `json:"device"`      // e.g., eth0, ens192
	MAC         string `json:"mac"`         // MAC address
	IPAddress   string `json:"ip_address"`  // Current IP
	Netmask     string `json:"netmask"`     // Current netmask
	Gateway     string `json:"gateway"`     // Current gateway
	DNS         []string `json:"dns"`       // DNS servers
	NetworkName string `json:"network_name"` // Source network name
}

// VMStatus represents the migration state of a VM.
type VMStatus string

const (
	VMStatusPending      VMStatus = "pending"      // Discovered, not yet migrated
	VMStatusConverting   VMStatus = "converting"   // Disk conversion in progress
	VMStatusUploading    VMStatus = "uploading"    // Uploading image to Glance
	VMStatusCreating     VMStatus = "creating"     // Creating instance on OpenStack
	VMStatusMigrated     VMStatus = "migrated"    // Successfully migrated
	VMStatusFailed       VMStatus = "failed"      // Migration failed
	VMStatusCompleted    VMStatus = "completed"   // Migration and verification complete
)

// Target represents a target OpenStack environment.
type Target struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AuthURL     string `json:"auth_url"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	ProjectName string `json:"project_name"`
	Region      string `json:"region"`
	DomainName  string `json:"domain_name"`
}

// MigrationJob represents a migration task.
type MigrationJob struct {
	ID         string         `json:"id"`
	VMID       string         `json:"vm_id"`
	Status     JobStatus      `json:"status"`
	StartedAt  time.Time      `json:"started_at"`
	CompletedAt time.Time     `json:"completed_at,omitempty"`
	Progress   float64        `json:"progress"` // 0-100
	CurrentStep string        `json:"current_step"`
	Error       string         `json:"error,omitempty"`
	InstanceID  string         `json:"instance_id,omitempty"`
	ImageID     string         `json:"image_id,omitempty"`
}

// JobStatus represents the state of a migration job.
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// MigrationOptions defines how to migrate a VM.
type MigrationOptions struct {
	Flavor           string   `json:"flavor"`           // OpenStack flavor name
	NetworkID        string   `json:"network_id"`       // Target network ID
	SecurityGroups   []string `json:"security_groups"`  // Security group IDs
	AvailabilityZone string   `json:"availability_zone"`
	ConvertDrivers   bool     `json:"convert_drivers"`  // Convert to virtio drivers
	InjectNetwork    bool   `json:"inject_network"`   // Inject network config into image
	BootFromVolume   bool   `json:"boot_from_volume"` // Boot from Cinder volume vs Glance image
}

// Result represents the result of a migration.
type Result struct {
	VMID          string     `json:"vm_id"`
	InstanceID    string     `json:"instance_id,omitempty"`
	ImageID       string     `json:"image_id,omitempty"`
	VolumeID      string     `json:"volume_id,omitempty"`
	Status        JobStatus  `json:"status"`
	Error         string     `json:"error,omitempty"`
	DurationSec   float64    `json:"duration_sec"`
	CompletedAt   time.Time  `json:"completed_at,omitempty"`
}

// Converter handles conversion of VM disk images.
type Converter interface {
	// ConvertDisk converts a disk from source format to QCOW2
	ConvertDisk(source Disk, targetPath string) error
	// InjectDrivers injects virtio drivers into a Windows disk image
	InjectDrivers(imagePath string, osType string) error
	// InjectNetwork injects network configuration into image
	InjectNetwork(imagePath string, network Network) error
	// GetDiskInfo returns info about a disk image
	GetDiskInfo(path string) (*DiskInfo, error)
}

// DiskInfo represents info about a disk image.
type DiskInfo struct {
	Path       string `json:"path"`
	Format     string `json:"format"`
	SizeGB     int    `json:"size_gb"`
	VirtualSize int64 `json:"virtual_size"`
	ActualSize int64 `json:"actual_size"`
}

// Discoverer discovers VMs from source hypervisors.
type Discoverer interface {
	// DiscoverVMs returns all VMs from the source
	DiscoverVMs() ([]VM, error)
	// GetVMDetails returns detailed info for a specific VM
	GetVMDetails(vmID string) (*VM, error)
}

// Migrator orchestrates the migration of a VM to OpenStack.
type Migrator interface {
	// MigrateVM migrates a VM to OpenStack
	MigrateVM(vm VM, target Target, opts MigrationOptions) (*Result, error)
	// GetJobStatus returns the status of a migration job
	GetJobStatus(jobID string) (*MigrationJob, error)
	// ListJobs returns all migration jobs
	ListJobs() []*MigrationJob
}

// CostEstimator estimates migration costs.
type CostEstimator struct {
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
	Provider         string  `json:"provider"`
	Region           string  `json:"region"`
	Timestamp        time.Time `json:"timestamp"`
}

// String returns a human-readable status.
func (vs VMStatus) String() string {
	return string(vs)
}

// String returns a human-readable job status.
func (js JobStatus) String() string {
	return string(js)
}
