# vm2osp - VM to OpenStack Migration Tool

**Migrate VMs from VMware, KVM, and Hyper-V to OpenStack**

[![Go Version](https://img.shields.io/github/go-mod/go-version/rahmankhanjohn/vm2osp)](https://github.com/rahmankhanjohn/vm2osp)
[![License](https://img.shields.io/github/license/rahmankhanjohn/vm2osp)](LICENSE)
[![Release](https://img.shields.io/github/v/release/rahmankhanjohn/vm2osp)](https://github.com/rahmankhanjohn/vm2osp/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/rahmankhanjohn/vm2osp/ci.yml)](https://github.com/rahmankhanjohn/vm2osp/actions)
[![Open Issues](https://img.shields.io/github/issues/rahmankhanjohn/vm2osp)](https://github.com/rahmankhanjohn/vm2osp/issues)
[![Open PRs](https://img.shields.io/github/issues-pr/rahmankhanjohn/vm2osp)](https://github.com/rahmankhanjohn/vm2osp/pulls)

## Why this exists

Open-source migration tools for OpenStack are limited. Many existing tools don't support all OpenStack distributions, leaving users of certain OpenStack distributions without a clear path to migrate VMs from VMware, KVM, or Hyper-V.

**vm2osp** fills that gap - it's an open-source VM-to-OpenStack migration tool that:

- Converts disk formats (VMDK, VHDX, QCOW2, RAW → QCOW2)
- Injects virtio drivers for Windows VMs
- Injects network configuration
- Uploads images to OpenStack Glance
- Boots instances on OpenStack Nova
- Works with any OpenStack-compatible cloud

## Architecture

```
┌─────────────────┐     converted disks     ┌─────────────────────────┐
│   Source VM     │ ─────────────────────►│   vm2osp                │
│  (VMware/KVM/   │   conversion + inject   │   (convert, upload,     │
│   Hyper-V)      │   drivers + network     │    boot instance)       │
└─────────────────┘                      └─────────────────────────┘
                                              │
                                              │ OpenStack API
                                              ▼
                                    ┌─────────────────────────┐
                                    │   OpenStack Target      │
                                    │  Glance/Cinder/Nova     │
                                    │   (Any OpenStack cloud) │
                                    └─────────────────────────┘
```

## Supported Conversions

| Source | Format | Target |
|--------|--------|--------|
| VMware ESXi/vCenter | VMDK | QCOW2 |
| KVM/libvirt | QCOW2, RAW | QCOW2 |
| Hyper-V | VHDX, VHD | QCOW2 |

## Installation

```bash
# Build from source
git clone https://github.com/rahmankhanjohn/vm2osp.git
cd vm2osp
go build -o vm2osp ./cmd/vm2osp/

# Or install directly
go install github.com/rahmankhanjohn/vm2osp/cmd/vm2osp@latest
```

## Usage

### 1. Discover VMs on source hypervisor

```bash
# KVM/libvirt
vm2osp --mode discover --source-type kvm --source-url qemu+tcp://host:16509

# VMware vCenter/ESXi
vm2osp --mode discover --source-type vmware \
  --source-url https://vcenter.example.com \
  --source-user administrator@vsphere.local \
  --source-pass secret

# Hyper-V
vm2osp --mode discover --source-type hyperv --source-url hyperv-host
```

### 2. Convert a disk image

```bash
vm2osp --mode convert \
  --disk-path /path/to/vm.vmdk \
  --disk-format vmdk \
  --output-path /path/to/vm.qcow2
```

### 3. Migrate a VM to OpenStack

```bash
vm2osp --mode migrate \
  --os-auth-url http://controller:5000/v3 \
  --os-username admin \
  --os-password secret \
  --os-project-name admin \
  --os-region RegionOne \
  --vm-uuid vm-123 \
  --vm-name "Production Web Server" \
  --source-host kvm-host-01 \
  --flavor m1.medium \
  --network-id <network-uuid> \
  --convert-drivers \
  --inject-network \
  --boot-from-volume
```

### 4. List images/servers in OpenStack

```bash
vm2osp --mode list-images --os-auth-url http://controller:5000/v3 ...
vm2osp --mode list-servers --os-auth-url http://controller:5000/v3 ...
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `OS_AUTH_URL` | OpenStack Keystone auth URL |
| `OS_USERNAME` | OpenStack username |
| `OS_PASSWORD` | OpenStack password |
| `OS_PROJECT_NAME` | OpenStack project/tenant name |
| `OS_REGION_NAME` | OpenStack region |
| `OS_USER_DOMAIN_NAME` | OpenStack user domain name |

## Development

```bash
# Build
go build -o vm2osp ./cmd/vm2osp/

# Test
go test ./...

# Lint
go vet ./...
```

## Roadmap

- [x] VMware/KVM/Hyper-V discovery stubs
- [x] Disk format conversion (VMDK→QCOW2, VHDX→QCOW2)
- [ ] QEMU img actual disk conversion (currently stubbed)
- [ ] Virtio driver injection for Windows
- [ ] Network config injection
- [ ] Full OpenStack migration workflow
- [ ] Web UI for migration management
- [ ] Kubernetes operator for automated migration
- [ ] Prometheus metrics endpoint
- [ ] Multi-target replication (DR)

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on how to contribute to vm2osp.

## License

MIT License