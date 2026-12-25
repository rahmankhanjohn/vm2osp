# vm2osp - VM to OpenStack Migration Tool

**Migrate VMs from VMware, KVM, and Hyper-V to OpenStack (including Mirantis OpenStack)**

## Why this exists

**Coriolis by Cloudbase** doesn't support Mirantis OpenStack. If you're running Mirantis OpenStack (like Pico Public Cloud does), you have no easy way to migrate VMs from VMware, KVM, or Hyper-V.

**vm2osp** fills that gap - it's an open-source VM-to-OpenStack migration tool that:

- Converts disk formats (VMDK, VHDX, QCOW2, RAW → QCOW2)
- Injects virtio drivers for Windows VMs
- Injects network configuration
- Uploads images to OpenStack Glance
- Boots instances on OpenStack Nova
- Supports Mirantis OpenStack, vanilla OpenStack, and any OpenStack-compatible cloud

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
                                    │   (Mirantis OK!)        │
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

## k0rdent Integration

vm2osp integrates with [k0rdent](https://github.com/k0rdent/k0rdent) - Mirantis' Kubernetes-based cluster management platform. After migrating VMs to OpenStack, you can manage them through k0rdent:

```yaml
# Example: k0rdent cluster with migrated VMs
apiVersion: k0rdent.mirantis.com/v1beta1
kind: ClusterDeployment
metadata:
  name: migrated-vms-cluster
  namespace: kcm-system
spec:
  template: {{ openstack_standalone_cp }}
  credential: openstack-credential
  config:
    controlPlane:
      instanceType: m1.medium
    controlPlaneNumber: 1
    region: RegionOne
    worker:
      instanceType: m1.large
    workersNumber: 2
```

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

## License

MIT License
