package conversion

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewConverter(t *testing.T) {
	c := NewConverter("/usr/bin/qemu-img", "/usr/share/virtio-win.iso")
	if c == nil {
		t.Fatal("expected non-nil converter")
	}
	if c.qemuImgPath != "/usr/bin/qemu-img" {
		t.Errorf("expected qemu-img path, got %s", c.qemuImgPath)
	}
	if c.virtioISO != "/usr/share/virtio-win.iso" {
		t.Errorf("expected virtio ISO path, got %s", c.virtioISO)
	}
}

func TestDetectDiskFormat(t *testing.T) {
	tests := []struct {
		path    string
		want    string
		wantErr bool
	}{
		{"/path/to/disk.vmdk", "vmdk", false},
		{"/path/to/disk.VMDK", "vmdk", false},
		{"/path/to/disk.vhdx", "vhdx", false},
		{"/path/to/disk.vhd", "vpc", false},
		{"/path/to/disk.qcow2", "qcow2", false},
		{"/path/to/disk.raw", "raw", false},
		{"/path/to/disk.img", "raw", false},
		{"/path/to/disk.unknown", "", true},
		{"/path/to/disk", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, err := detectDiskFormat(tt.path)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("detectDiskFormat(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestConvertDiskCreatesTarget(t *testing.T) {
	tmpDir := t.TempDir()
	sourcePath := filepath.Join(tmpDir, "source.vmdk")
	targetPath := filepath.Join(tmpDir, "converted", "target.qcow2")

	// Create a dummy source file
	if err := os.WriteFile(sourcePath, []byte("dummy disk data"), 0644); err != nil {
		t.Fatalf("failed to create source file: %v", err)
	}

	c := NewConverter("/usr/bin/qemu-img", "")
	if err := c.ConvertDisk(sourcePath, targetPath); err != nil {
		t.Fatalf("ConvertDisk returned error: %v", err)
	}

	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		t.Error("expected target file to be created")
	}
}

func TestConvertDiskInvalidFormat(t *testing.T) {
	tmpDir := t.TempDir()
	sourcePath := filepath.Join(tmpDir, "source.xyz")
	targetPath := filepath.Join(tmpDir, "target.qcow2")

	if err := os.WriteFile(sourcePath, []byte("data"), 0644); err != nil {
		t.Fatalf("failed to create source file: %v", err)
	}

	c := NewConverter("/usr/bin/qemu-img", "")
	if err := c.ConvertDisk(sourcePath, targetPath); err == nil {
		t.Error("expected error for unknown disk format")
	}
}

func TestInjectDriversNonWindows(t *testing.T) {
	tmpDir := t.TempDir()
	imagePath := filepath.Join(tmpDir, "linux.qcow2")
	if err := os.WriteFile(imagePath, []byte("linux image"), 0644); err != nil {
		t.Fatalf("failed to create image: %v", err)
	}

	c := NewConverter("/usr/bin/qemu-img", "")
	if err := c.InjectDrivers(imagePath, "linux"); err != nil {
		t.Errorf("InjectDrivers for linux should not error: %v", err)
	}
}

func TestInjectDriversWindowsMissingISO(t *testing.T) {
	tmpDir := t.TempDir()
	imagePath := filepath.Join(tmpDir, "windows.qcow2")
	if err := os.WriteFile(imagePath, []byte("windows image"), 0644); err != nil {
		t.Fatalf("failed to create image: %v", err)
	}

	c := NewConverter("/usr/bin/qemu-img", "/nonexistent/virtio-win.iso")
	if err := c.InjectDrivers(imagePath, "windows"); err == nil {
		t.Error("expected error for missing virtio ISO")
	}
}

func TestInjectNetwork(t *testing.T) {
	tmpDir := t.TempDir()
	imagePath := filepath.Join(tmpDir, "image.qcow2")
	if err := os.WriteFile(imagePath, []byte("image data"), 0644); err != nil {
		t.Fatalf("failed to create image: %v", err)
	}

	c := NewConverter("/usr/bin/qemu-img", "")
	if err := c.InjectNetwork(imagePath, "eth0"); err != nil {
		t.Errorf("InjectNetwork returned error: %v", err)
	}
}

func TestGetDiskInfoNotImplemented(t *testing.T) {
	c := NewConverter("/usr/bin/qemu-img", "")
	if _, err := c.GetDiskInfo("/nonexistent/disk.qcow2"); err == nil {
		t.Error("expected error for GetDiskInfo (not implemented)")
	}
}
