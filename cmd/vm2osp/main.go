package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/rahmankhanjohn/vm2osp/pkg/conversion"
	"github.com/rahmankhanjohn/vm2osp/pkg/discovery"
	"github.com/rahmankhanjohn/vm2osp/pkg/openstack"
	"github.com/rahmankhanjohn/vm2osp/pkg/orchestration"
	"github.com/rahmankhanjohn/vm2osp/pkg/vm2osp"
)

func main() {
	// OpenStack connection
	authURL := flag.String("os-auth-url", os.Getenv("OS_AUTH_URL"), "OpenStack auth URL")
	username := flag.String("os-username", os.Getenv("OS_USERNAME"), "OpenStack username")
	password := flag.String("os-password", os.Getenv("OS_PASSWORD"), "OpenStack password")
	projectName := flag.String("os-project-name", os.Getenv("OS_PROJECT_NAME"), "OpenStack project name")
	region := flag.String("os-region", os.Getenv("OS_REGION_NAME"), "OpenStack region")
	domainName := flag.String("os-domain", os.Getenv("OS_USER_DOMAIN_NAME"), "OpenStack domain")

	// Operation mode
	mode := flag.String("mode", "discover", "Mode: discover, convert, migrate, list-images, list-servers")

	// VM arguments
	vmUUID := flag.String("vm-uuid", "", "VM UUID to migrate")
	vmName := flag.String("vm-name", "", "VM name")
	sourceHost := flag.String("source-host", "", "Source hypervisor hostname")
	sourceType := flag.String("source-type", "kvm", "Source type: kvm, vmware, hyperv")

	// Source connection (for discovery)
	sourceURL := flag.String("source-url", "", "Source hypervisor URL (vCenter/ESXi/libvirt)")
	sourceUser := flag.String("source-user", "", "Source hypervisor username")
	sourcePass := flag.String("source-pass", "", "Source hypervisor password")

	// Migration options
	flavor := flag.String("flavor", "m1.medium", "OpenStack flavor name")
	networkID := flag.String("network-id", "", "Target network ID")
	convertDrivers := flag.Bool("convert-drivers", true, "Convert to virtio drivers")
	injectNetwork := flag.Bool("inject-network", true, "Inject network config into image")
	bootFromVolume := flag.Bool("boot-from-volume", true, "Boot from Cinder volume")

	// Disk image
	diskPath := flag.String("disk-path", "", "Path to disk image file (for convert-only mode)")
	diskFormat := flag.String("disk-format", "", "Disk format: vmdk, vhdx, qcow2, raw")
	outputPath := flag.String("output-path", "", "Output path for converted disk")

	flag.Parse()

	// Create converter
	converter := conversion.NewConverter("qemu-img", "/usr/share/virtio-win/virtio-win.iso")

	// The OpenStack client is only created for modes that talk to OpenStack,
	// so local-only modes (discover, convert) work without credentials.
	newOpenStackClient := func() *openstack.Client {
		ocClient, err := openstack.NewClient(*authURL, *username, *password, *projectName, *region, *domainName)
		if err != nil {
			log.Fatalf("Failed to create OpenStack client: %v", err)
		}
		return ocClient
	}

	// Create migrator (client attached lazily per mode)
	migrator := orchestration.NewMigrator(nil, converter, nil)

	switch *mode {
	case "discover":
		runDiscover(migrator, *sourceType, *sourceURL, *sourceUser, *sourcePass)
	case "convert":
		if *diskPath == "" {
			log.Fatal("disk-path is required for convert mode")
		}
		if *outputPath == "" {
			log.Fatal("output-path is required for convert mode")
		}
		if *diskFormat == "" {
			log.Fatal("disk-format is required for convert mode")
		}
		if err := converter.ConvertDisk(*diskPath, *outputPath); err != nil {
			log.Fatalf("Conversion failed: %v", err)
		}
		log.Printf("Disk converted: %s -> %s", *diskPath, *outputPath)
	case "migrate":
		if *vmUUID == "" {
			log.Fatal("vm-uuid is required for migrate mode")
		}

		vm := vm2osp.VM{
			ID:        *vmUUID,
			Name:      *vmName,
			Source:    *sourceHost,
			UUID:      *vmUUID,
			Status:    vm2osp.VMStatusPending,
			CreatedAt: time.Now(),
		}

		opts := vm2osp.MigrationOptions{
			Flavor:         *flavor,
			NetworkID:      *networkID,
			ConvertDrivers: *convertDrivers,
			InjectNetwork:  *injectNetwork,
			BootFromVolume: *bootFromVolume,
		}

		target := vm2osp.Target{
			ID:          "openstack-" + *region,
			Name:        "OpenStack " + *region,
			AuthURL:     *authURL,
			Username:    *username,
			Password:    *password,
			ProjectName: *projectName,
			Region:      *region,
			DomainName:  *domainName,
		}

		migrator = orchestration.NewMigrator(nil, converter, newOpenStackClient())

		job, err := migrator.MigrateVM(vm, target, opts)
		if err != nil {
			log.Fatalf("Migration failed: %v", err)
		}

		log.Printf("Migration complete: %s -> %s", vm.Name, job.ID)
		if job.InstanceID != "" {
			log.Printf("Instance ID: %s", job.InstanceID)
		}
		if job.ImageID != "" {
			log.Printf("Image ID: %s", job.ImageID)
		}
	case "list-images":
		ocClient := newOpenStackClient()
		images, err := ocClient.ListImages()
		if err != nil {
			log.Fatalf("Failed to list images: %v", err)
		}
		fmt.Println("Images in OpenStack:")
		for _, img := range images {
			fmt.Printf("  %s - %s (%s)\n", img.ID, img.Name, img.Status)
		}
	case "list-servers":
		ocClient := newOpenStackClient()
		servers, err := ocClient.ListServers()
		if err != nil {
			log.Fatalf("Failed to list servers: %v", err)
		}
		fmt.Println("Servers in OpenStack:")
		for _, s := range servers {
			fmt.Printf("  %s - %s (%s)\n", s.ID, s.Name, s.Status)
		}
	default:
		log.Fatalf("Unknown mode: %s (valid: discover, convert, migrate, list-images, list-servers)", *mode)
	}
}

func runDiscover(m *orchestration.Migrator, sourceType, sourceURL, sourceUser, sourcePass string) {
	var d vm2osp.Discoverer

	switch sourceType {
	case "vmware":
		if sourceURL == "" || sourceUser == "" {
			log.Fatal("source-url and source-user are required for VMware discovery")
		}
		d = discovery.NewVMwareDiscoverer(sourceURL, sourceUser, sourcePass, false)
	case "kvm":
		if sourceURL == "" {
			log.Fatal("source-url is required for KVM discovery")
		}
		d = discovery.NewKVMDiscoverer(sourceURL)
	case "hyperv":
		if sourceURL == "" {
			log.Fatal("source-url is required for Hyper-V discovery")
		}
		d = discovery.NewHyperVDiscoverer(sourceURL)
	default:
		log.Fatalf("Unknown source type: %s (valid: kvm, vmware, hyperv)", sourceType)
	}

	vms, err := d.DiscoverVMs()
	if err != nil {
		log.Fatalf("Discovery failed: %v", err)
	}

	if len(vms) == 0 {
		log.Println("No VMs discovered")
		return
	}

	fmt.Printf("Discovered %d VM(s):\n", len(vms))
	for _, vm := range vms {
		fmt.Printf("  %s (%s) - %s - %s\n", vm.Name, vm.UUID, vm.Source, vm.OSType)
		for _, disk := range vm.Disks {
			fmt.Printf("    Disk: %s (%d GB, %s)\n", disk.Device, disk.SizeGB, disk.Format)
		}
		for _, net := range vm.Networks {
			fmt.Printf("    Network: %s (%s, %s)\n", net.Device, net.IPAddress, net.MAC)
		}
	}
}
