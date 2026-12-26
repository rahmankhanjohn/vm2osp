package vm2osp

import (
	"testing"
	"time"
)

func TestVMStatusString(t *testing.T) {
	tests := []struct {
		status VMStatus
		want   string
	}{
		{VMStatusPending, "pending"},
		{VMStatusConverting, "converting"},
		{VMStatusUploading, "uploading"},
		{VMStatusCreating, "creating"},
		{VMStatusMigrated, "migrated"},
		{VMStatusFailed, "failed"},
		{VMStatusCompleted, "completed"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.status.String(); got != tt.want {
				t.Errorf("VMStatus.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestJobStatusString(t *testing.T) {
	tests := []struct {
		status JobStatus
		want   string
	}{
		{JobStatusPending, "pending"},
		{JobStatusRunning, "running"},
		{JobStatusCompleted, "completed"},
		{JobStatusFailed, "failed"},
		{JobStatusCancelled, "cancelled"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.status.String(); got != tt.want {
				t.Errorf("JobStatus.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewVM(t *testing.T) {
	vm := VM{
		ID:        "vm-123",
		Name:      "web-server",
		Source:    "kvm",
		SourceID:  "550e8400-e29b-41d4-a716-446655440000",
		UUID:      "550e8400-e29b-41d4-a716-446655440000",
		CPUs:      4,
		MemoryMB:  8192,
		OSType:    "linux",
		OSVersion: "ubuntu-22.04",
		Status:    VMStatusPending,
		CreatedAt: time.Now(),
	}

	if vm.ID != "vm-123" {
		t.Errorf("expected ID vm-123, got %s", vm.ID)
	}
	if vm.CPUs != 4 {
		t.Errorf("expected CPUs 4, got %d", vm.CPUs)
	}
	if vm.Status != VMStatusPending {
		t.Errorf("expected status pending, got %s", vm.Status)
	}
}

func TestNewDisk(t *testing.T) {
	disk := Disk{
		Device:     "/dev/sda",
		SizeGB:     100,
		Format:     "qcow2",
		Path:       "/var/lib/libvirt/images/disk.qcow2",
		Controller: "virtio",
		Bootable:   true,
	}

	if disk.SizeGB != 100 {
		t.Errorf("expected SizeGB 100, got %d", disk.SizeGB)
	}
	if !disk.Bootable {
		t.Error("expected disk to be bootable")
	}
}

func TestNewNetwork(t *testing.T) {
	net := Network{
		Device:      "eth0",
		MAC:         "00:11:22:33:44:55",
		IPAddress:   "10.0.0.5",
		Netmask:     "255.255.255.0",
		Gateway:     "10.0.0.1",
		DNS:         []string{"8.8.8.8", "1.1.1.1"},
		NetworkName: "default",
	}

	if len(net.DNS) != 2 {
		t.Errorf("expected 2 DNS servers, got %d", len(net.DNS))
	}
	if net.IPAddress != "10.0.0.5" {
		t.Errorf("expected IP 10.0.0.5, got %s", net.IPAddress)
	}
}

func TestNewTarget(t *testing.T) {
	target := Target{
		ID:          "openstack-regionone",
		Name:        "OpenStack RegionOne",
		AuthURL:     "https://controller:5000/v3",
		Username:    "admin",
		Password:    "secret",
		ProjectName: "admin",
		Region:      "RegionOne",
		DomainName:  "Default",
	}

	if target.AuthURL != "https://controller:5000/v3" {
		t.Errorf("expected auth URL, got %s", target.AuthURL)
	}
	if target.Region != "RegionOne" {
		t.Errorf("expected region RegionOne, got %s", target.Region)
	}
}

func TestNewMigrationJob(t *testing.T) {
	now := time.Now()
	job := MigrationJob{
		ID:          "migrate-123",
		VMID:        "vm-456",
		Status:      JobStatusRunning,
		StartedAt:   now,
		Progress:    50,
		CurrentStep: "Converting disk images",
	}

	if job.Status != JobStatusRunning {
		t.Errorf("expected status running, got %s", job.Status)
	}
	if job.Progress != 50 {
		t.Errorf("expected progress 50, got %f", job.Progress)
	}
}

func TestNewMigrationOptions(t *testing.T) {
	opts := MigrationOptions{
		Flavor:           "m1.medium",
		NetworkID:        "net-123",
		SecurityGroups:   []string{"sg-1", "sg-2"},
		AvailabilityZone: "nova",
		ConvertDrivers:   true,
		InjectNetwork:    true,
		BootFromVolume:   true,
	}

	if len(opts.SecurityGroups) != 2 {
		t.Errorf("expected 2 security groups, got %d", len(opts.SecurityGroups))
	}
	if !opts.BootFromVolume {
		t.Error("expected boot from volume")
	}
}

func TestNewResult(t *testing.T) {
	result := Result{
		VMID:        "vm-789",
		InstanceID:  "server-123",
		ImageID:     "image-456",
		Status:      JobStatusCompleted,
		DurationSec: 300.5,
	}

	if result.Status != JobStatusCompleted {
		t.Errorf("expected status completed, got %s", result.Status)
	}
	if result.DurationSec != 300.5 {
		t.Errorf("expected duration 300.5, got %f", result.DurationSec)
	}
}

func TestDiskInfo(t *testing.T) {
	info := DiskInfo{
		Path:        "/tmp/disk.qcow2",
		Format:      "qcow2",
		SizeGB:      100,
		VirtualSize: 107374182400,
		ActualSize:  53687091200,
	}

	if info.SizeGB != 100 {
		t.Errorf("expected SizeGB 100, got %d", info.SizeGB)
	}
	if info.Format != "qcow2" {
		t.Errorf("expected format qcow2, got %s", info.Format)
	}
}
