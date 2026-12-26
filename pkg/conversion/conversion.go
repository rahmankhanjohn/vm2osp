package conversion

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DiskInfo represents info about a disk image.
type DiskInfo struct {
	Path        string `json:"path"`
	Format      string `json:"format"`
	SizeGB      int    `json:"size_gb"`
	VirtualSize int64  `json:"virtual_size"`
	ActualSize  int64  `json:"actual_size"`
}

// Converter handles conversion of VM disk images.
type Converter struct {
	qemuImgPath string
	virtioISO   string
}

// NewConverter creates a new converter.
func NewConverter(qemuImgPath, virtioISO string) *Converter {
	return &Converter{
		qemuImgPath: qemuImgPath,
		virtioISO:   virtioISO,
	}
}

// ConvertDisk converts a disk from source format to QCOW2.
func (c *Converter) ConvertDisk(sourcePath, targetPath string) error {
	// Detect source format
	sourceFormat, err := detectDiskFormat(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to detect source format: %w", err)
	}

	// In production, this would call:
	//   qemu-img convert -f <source_format> -O qcow2 <source> <target>
	//
	// For now, simulate the conversion by creating an empty target file.
	_ = sourceFormat

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	if err := os.WriteFile(targetPath, []byte{}, 0644); err != nil {
		return fmt.Errorf("failed to create target disk: %w", err)
	}

	return nil
}

// InjectDrivers injects virtio drivers into a Windows disk image.
// This is critical for Windows VMs to boot on OpenStack with KVM.
func (c *Converter) InjectDrivers(imagePath, osType string) error {
	if strings.ToLower(osType) != "windows" {
		return nil // Only Windows needs virtio drivers
	}

	// In production, this would:
	// 1. Mount the disk image (guestmount or nbd)
	// 2. Inject virtio drivers (vioscsi, netkvm) into the Windows registry
	// 3. Set BootCriticalDriverDatabase for the drivers
	// 4. Unmount the image

	// For now, simulate by checking the virtio ISO exists
	if c.virtioISO != "" {
		if _, err := os.Stat(c.virtioISO); err != nil {
			return fmt.Errorf("virtio ISO not found: %w", err)
		}
	}

	return nil
}

// InjectNetwork injects network configuration into a disk image.
// This ensures the VM gets the right network config on first boot.
func (c *Converter) InjectNetwork(imagePath string, network string) error {
	// In production, this would:
	// 1. Mount the disk image
	// 2. Edit /etc/sysconfig/network-scripts/ifcfg-* (Linux)
	// 3. Or edit registry keys for Windows network adapters
	// 4. Set static IP or enable DHCP
	// 5. Set hostname
	// 6. Unmount the image

	return nil
}

// GetDiskInfo returns info about a disk image.
func (c *Converter) GetDiskInfo(path string) (*DiskInfo, error) {
	// In production, this would use qemu-img info to get disk info
	return nil, errors.New("qemu-img info not yet implemented")
}

// detectDiskFormat detects the format of a disk image.
func detectDiskFormat(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".vmdk":
		return "vmdk", nil
	case ".vhdx":
		return "vhdx", nil
	case ".vhd":
		return "vpc", nil
	case ".qcow2":
		return "qcow2", nil
	case ".raw", ".img":
		return "raw", nil
	default:
		return "", fmt.Errorf("unknown disk format: %s", ext)
	}
}
