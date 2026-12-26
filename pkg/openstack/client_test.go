package openstack

import (
	"testing"
)

func TestImageInfo(t *testing.T) {
	img := ImageInfo{
		ID:         "image-123",
		Name:       "ubuntu-22.04",
		Status:     "active",
		Size:       10737418240,
		DiskFormat: "qcow2",
	}

	if img.ID != "image-123" {
		t.Errorf("expected ID image-123, got %s", img.ID)
	}
	if img.Status != "active" {
		t.Errorf("expected status active, got %s", img.Status)
	}
}

func TestVolumeInfo(t *testing.T) {
	vol := VolumeInfo{
		ID:               "vol-123",
		Name:             "boot-volume",
		Status:           "available",
		Size:             100,
		AvailabilityZone: "nova",
	}

	if vol.Size != 100 {
		t.Errorf("expected size 100, got %d", vol.Size)
	}
	if vol.Status != "available" {
		t.Errorf("expected status available, got %s", vol.Status)
	}
}

func TestServerInfo(t *testing.T) {
	srv := ServerInfo{
		ID:       "server-123",
		Name:     "web-server",
		Status:   "ACTIVE",
		Flavor:   "m1.medium",
		Networks: []string{"net-1"},
	}

	if srv.ID != "server-123" {
		t.Errorf("expected ID server-123, got %s", srv.ID)
	}
	if len(srv.Networks) != 1 {
		t.Errorf("expected 1 network, got %d", len(srv.Networks))
	}
}
