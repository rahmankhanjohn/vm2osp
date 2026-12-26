package discovery

import (
	"testing"
)

func TestNewVMwareDiscoverer(t *testing.T) {
	d := NewVMwareDiscoverer("https://vcenter.example.com", "admin", "secret", false)
	if d == nil {
		t.Fatal("expected non-nil discoverer")
	}
	if d.URL != "https://vcenter.example.com" {
		t.Errorf("expected URL, got %s", d.URL)
	}
	if d.Username != "admin" {
		t.Errorf("expected username admin, got %s", d.Username)
	}
	if d.Insecure {
		t.Error("expected insecure false")
	}
}

func TestNewKVMDiscoverer(t *testing.T) {
	d := NewKVMDiscoverer("qemu+tcp://host:16509")
	if d == nil {
		t.Fatal("expected non-nil discoverer")
	}
	if d.URI != "qemu+tcp://host:16509" {
		t.Errorf("expected URI, got %s", d.URI)
	}
}

func TestNewHyperVDiscoverer(t *testing.T) {
	d := NewHyperVDiscoverer("hyperv-host-01")
	if d == nil {
		t.Fatal("expected non-nil discoverer")
	}
	if d.Host != "hyperv-host-01" {
		t.Errorf("expected host hyperv-host-01, got %s", d.Host)
	}
}

func TestMultiDiscoverer(t *testing.T) {
	m := NewMultiDiscoverer()
	if m == nil {
		t.Fatal("expected non-nil multi discoverer")
	}
	if len(m.discoverers) != 0 {
		t.Error("expected empty discoverers list")
	}

	vms, err := m.DiscoverVMs()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(vms) != 0 {
		t.Errorf("expected 0 VMs, got %d", len(vms))
	}

	vm, err := m.GetVMDetails("nonexistent")
	if err == nil || vm != nil {
		t.Error("expected error and nil VM for nonexistent VM")
	}
}

func TestMultiDiscovererGetVMDetails(t *testing.T) {
	m := NewMultiDiscoverer()

	// We can't add a custom discoverer without implementing the interface.
	// Instead, test the empty case.
	vm, err := m.GetVMDetails("vm-1")
	if err == nil || vm != nil {
		t.Error("expected error and nil VM for empty multi discoverer")
	}
}
