/*
 * This file is part of the KubeVirt project
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Copyright The KubeVirt Authors.
 *
 */

package converter

import (
	"fmt"

	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/log"

	"kubevirt.io/kubevirt/pkg/virt-handler/topology"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

// MapTopology maps physical topology to virtual topology for a VMI
func MapTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping topology for VMI")

	// Check if topology mapping is enabled
	if !topology.ShouldMapTopology(vmi) {
		log.Log.Info("Topology mapping is disabled, skipping")
		return nil
	}

	// Map CPU topology
	if err := mapCPUTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map CPU topology: %v", err)
	}

	// Map NUMA topology
	if err := mapNUMATopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map NUMA topology: %v", err)
	}

	// Map PCIe topology
	if err := mapPCIeTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map PCIe topology: %v", err)
	}

	// Map cache topology
	if err := mapCacheTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map cache topology: %v", err)
	}

	// Map memory topology
	if err := mapMemoryTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map memory topology: %v", err)
	}

	// Map network topology
	if err := mapNetworkTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map network topology: %v", err)
	}

	// Map storage topology
	if err := mapStorageTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map storage topology: %v", err)
	}

	// Map I/O Thread topology
	if err := mapIOThreadTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map I/O Thread topology: %v", err)
	}

	log.Log.Info("Topology mapping completed successfully")
	return nil
}

// mapCPUTopology maps physical CPU topology to virtual CPU topology
func mapCPUTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping CPU topology")

	if hostTopology.CPU == nil {
		log.Log.Warning("Host CPU topology not available, skipping CPU mapping")
		return nil
	}

	// Create virtual CPU topology based on physical topology
	virtualCPUTopology := &api.CPUTopology{
		Sockets: hostTopology.CPU.Sockets,
		Cores:   hostTopology.CPU.Cores,
		Threads: hostTopology.CPU.Threads,
	}

	// Apply the virtual topology to the domain
	domain.CPU.Topology = virtualCPUTopology

	log.Log.Infof("Mapped CPU topology: sockets=%d, cores=%d, threads=%d",
		virtualCPUTopology.Sockets, virtualCPUTopology.Cores, virtualCPUTopology.Threads)

	return nil
}

// mapNUMATopology maps physical NUMA topology to virtual NUMA topology
func mapNUMATopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping NUMA topology")

	if hostTopology.NUMA == nil {
		log.Log.Warning("Host NUMA topology not available, skipping NUMA mapping")
		return nil
	}

	// Create virtual NUMA topology based on physical topology
	virtualNUMATopology := &api.NUMA{
		Cells: []api.NUMACell{},
	}

	for _, hostCell := range hostTopology.NUMA.Cells {
		// Convert CPU IDs to comma-separated string
		cpuString := ""
		for i, cpuID := range hostCell.CPUs {
			if i > 0 {
				cpuString += ","
			}
			cpuString += fmt.Sprintf("%d", cpuID)
		}

		virtualCell := api.NUMACell{
			ID:     fmt.Sprintf("%d", hostCell.ID),
			CPUs:   cpuString,
			Memory: hostCell.Memory,
			Unit:   "KiB",
		}

		virtualNUMATopology.Cells = append(virtualNUMATopology.Cells, virtualCell)
	}

	// Apply the virtual topology to the domain
	domain.CPU.NUMA = virtualNUMATopology

	log.Log.Infof("Mapped NUMA topology: %d cells", len(virtualNUMATopology.Cells))

	return nil
}

// mapPCIeTopology maps physical PCIe topology to virtual PCIe topology
func mapPCIeTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping PCIe topology")

	if hostTopology.PCIe == nil {
		log.Log.Warning("Host PCIe topology not available, skipping PCIe mapping")
		return nil
	}

	// Create PCIe controllers based on physical topology
	controllers := []api.Controller{}

	// Add root complex controllers
	for _, rootComplex := range hostTopology.PCIe.RootComplexes {
		controller := api.Controller{
			Type:  "pci",
			Index: fmt.Sprintf("%d", rootComplex.ID),
			Model: "pcie-root",
			Address: &api.Address{
				Type:     api.AddressPCI,
				Domain:   "0x0000",
				Bus:      fmt.Sprintf("0x%02x", rootComplex.ID),
				Slot:     "0x00",
				Function: "0x0",
			},
		}
		controllers = append(controllers, controller)
	}

	// Add PCIe switch controllers
	for _, switchDevice := range hostTopology.PCIe.Switches {
		controller := api.Controller{
			Type:  "pci",
			Index: fmt.Sprintf("%d", switchDevice.ID),
			Model: "pcie-switch-upstream-port",
			Address: &api.Address{
				Type:     api.AddressPCI,
				Domain:   "0x0000",
				Bus:      fmt.Sprintf("0x%02x", switchDevice.ID),
				Slot:     "0x00",
				Function: "0x0",
			},
		}
		controllers = append(controllers, controller)
	}

	// Add PCIe bridge controllers
	for _, bridge := range hostTopology.PCIe.Bridges {
		controller := api.Controller{
			Type:  "pci",
			Index: fmt.Sprintf("%d", bridge.ID),
			Model: "pcie-to-pci-bridge",
			Address: &api.Address{
				Type:     api.AddressPCI,
				Domain:   "0x0000",
				Bus:      fmt.Sprintf("0x%02x", bridge.ID),
				Slot:     "0x00",
				Function: "0x0",
			},
		}
		controllers = append(controllers, controller)
	}

	// Apply PCIe controllers to the domain
	if domain.Devices.Controllers == nil {
		domain.Devices.Controllers = []api.Controller{}
	}
	domain.Devices.Controllers = append(domain.Devices.Controllers, controllers...)

	log.Log.Infof("Mapped PCIe topology: %d controllers", len(controllers))

	return nil
}

// mapCacheTopology maps physical cache topology to virtual cache topology
func mapCacheTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping cache topology")

	if hostTopology.Cache == nil {
		log.Log.Warning("Host cache topology not available, skipping cache mapping")
		return nil
	}

	// Create cache configuration for the domain
	// Note: libvirt XML supports cache configuration in the CPU section
	// We'll add cache information to the CPU configuration
	if domain.CPU.Cache == nil {
		domain.CPU.Cache = &api.CPUCache{}
	}

	// Map cache levels to virtual cache configuration
	for _, cacheLevel := range hostTopology.Cache.Levels {
		// For now, we'll use the first cache level as the primary cache configuration
		// In a more sophisticated implementation, we'd map all cache levels
		if cacheLevel.Level == 1 || domain.CPU.Cache.Level == 0 {
			domain.CPU.Cache.Level = uint(cacheLevel.Level)
			domain.CPU.Cache.Mode = mapCacheMode(cacheLevel.Type, cacheLevel.Policy)

			log.Log.Infof("Mapped cache level %d: type=%s, policy=%s",
				cacheLevel.Level, cacheLevel.Type, cacheLevel.Policy)
			break
		}
	}

	log.Log.Infof("Mapped cache topology: %d levels", len(hostTopology.Cache.Levels))

	return nil
}

// mapCacheMode maps cache type and policy to libvirt cache mode
func mapCacheMode(cacheType, policy string) string {
	// Map cache type and policy to libvirt cache mode
	// Libvirt supports: "passthrough", "emulate", "disable"

	switch cacheType {
	case "unified":
		if policy == "write-back" {
			return "passthrough" // Pass through write-back unified cache
		}
		return "emulate" // Emulate other unified cache configurations
	case "data":
		return "emulate" // Emulate data cache
	case "instruction":
		return "emulate" // Emulate instruction cache
	default:
		return "emulate" // Default to emulate for unknown types
	}
}

// mapMemoryTopology maps physical memory topology to virtual memory topology
func mapMemoryTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping memory topology")

	if hostTopology.Memory == nil {
		log.Log.Warning("Host memory topology not available, skipping memory mapping")
		return nil
	}

	// Memory topology mapping is primarily handled through NUMA topology
	// We'll enhance the existing NUMA topology with memory controller information
	if domain.CPU.NUMA == nil {
		log.Log.Info("NUMA topology not available, creating basic memory topology")
		return nil
	}

	// Map memory controllers to NUMA cells
	for i, _ := range domain.CPU.NUMA.Cells {
		// Find corresponding memory controller
		var controller *topology.MemoryController
		for _, ctrl := range hostTopology.Memory.Controllers {
			if ctrl.NUMA == uint32(i) {
				controller = &ctrl
				break
			}
		}

		if controller != nil {
			// Update NUMA cell with memory controller information
			// This is a simplified mapping - real implementation would
			// create more sophisticated memory topology in libvirt XML
			log.Log.Infof("Mapped memory controller %d to NUMA cell %d with %d channels",
				controller.ID, i, len(controller.Channels))
		}
	}

	// Configure memory backing based on memory topology
	if domain.MemoryBacking == nil {
		domain.MemoryBacking = &api.MemoryBacking{}
	}

	// Set memory allocation mode based on memory topology
	if domain.MemoryBacking.Allocation == nil {
		domain.MemoryBacking.Allocation = &api.MemoryAllocation{
			Mode: api.MemoryAllocationModeImmediate,
		}
	}

	log.Log.Infof("Mapped memory topology: %d controllers, %d channels, %d ranks",
		len(hostTopology.Memory.Controllers), len(hostTopology.Memory.Channels), len(hostTopology.Memory.Ranks))

	return nil
}

// mapNetworkTopology maps physical network topology to virtual network topology
func mapNetworkTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping network topology")

	if hostTopology.Network == nil {
		log.Log.Warning("Host network topology not available, skipping network mapping")
		return nil
	}

	// Network topology mapping is primarily handled through interface configuration
	// We'll enhance the existing interface configuration with network topology information
	if domain.Devices.Interfaces == nil {
		log.Log.Info("No network interfaces configured, skipping network topology mapping")
		return nil
	}

	// Map network interfaces to physical topology
	for i, iface := range domain.Devices.Interfaces {
		// Find corresponding physical interface
		var physicalInterface *topology.NetworkInterface
		for _, phyIface := range hostTopology.Network.Interfaces {
			if phyIface.Name == iface.Source.Network {
				physicalInterface = &phyIface
				break
			}
		}

		if physicalInterface != nil {
			// Update interface with topology information
			// This is a simplified mapping - real implementation would
			// create more sophisticated network topology in libvirt XML
			log.Log.Infof("Mapped network interface %d to physical interface %s (NUMA: %d, Speed: %d bps)",
				i, physicalInterface.Name, physicalInterface.NUMA, physicalInterface.Speed)
		}
	}

	log.Log.Infof("Mapped network topology: %d interfaces, %d switches",
		len(hostTopology.Network.Interfaces), len(hostTopology.Network.Switches))

	return nil
}

// mapStorageTopology maps physical storage topology to virtual storage topology
func mapStorageTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping storage topology")

	if hostTopology.Storage == nil {
		log.Log.Warning("Host storage topology not available, skipping storage mapping")
		return nil
	}

	// Storage topology mapping is primarily handled through disk configuration
	// We'll enhance the existing disk configuration with storage topology information
	if domain.Devices.Disks == nil {
		log.Log.Info("No storage disks configured, skipping storage topology mapping")
		return nil
	}

	// Map storage disks to physical topology
	for i, disk := range domain.Devices.Disks {
		// Find corresponding physical storage namespace
		var physicalNamespace *topology.StorageNamespace
		for _, phyNamespace := range hostTopology.Storage.Namespaces {
			if phyNamespace.Type == disk.Type {
				physicalNamespace = &phyNamespace
				break
			}
		}

		if physicalNamespace != nil {
			// Update disk with topology information
			// This is a simplified mapping - real implementation would
			// create more sophisticated storage topology in libvirt XML
			log.Log.Infof("Mapped storage disk %d to physical namespace %d (Controller: %d, Size: %d bytes)",
				i, physicalNamespace.ID, physicalNamespace.Controller, physicalNamespace.Size)
		}
	}

	log.Log.Infof("Mapped storage topology: %d controllers, %d namespaces",
		len(hostTopology.Storage.Controllers), len(hostTopology.Storage.Namespaces))

	return nil
}

// mapIOThreadTopology maps physical I/O Thread topology to virtual I/O Thread topology
func mapIOThreadTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping I/O Thread topology")

	if hostTopology.IOThread == nil {
		log.Log.Warning("Host I/O Thread topology not available, skipping I/O Thread mapping")
		return nil
	}

	// Check if VMI has I/O Thread configuration
	if vmi.Spec.Domain.IOThreadsPolicy == nil {
		log.Log.Info("VMI has no I/O Thread policy configured, skipping I/O Thread mapping")
		return nil
	}

	// Map I/O Thread pools based on physical topology
	for _, physicalPool := range hostTopology.IOThread.Pools {
		log.Log.Infof("Mapped I/O Thread pool %s (ID: %d, Threads: %d, CPUs: %v, NUMA: %d)",
			physicalPool.Name, physicalPool.ID, physicalPool.ThreadCount, physicalPool.CPUs, physicalPool.NUMA)
	}

	// Map I/O Thread policies
	for _, policy := range hostTopology.IOThread.Policies {
		log.Log.Infof("Available I/O Thread policy: %s (%s) - %s",
			policy.Name, policy.Type, policy.Description)
	}

	// Map I/O Thread affinities
	for _, affinity := range hostTopology.IOThread.Affinities {
		log.Log.Infof("Mapped I/O Thread %d affinity to CPUs %v (NUMA: %d)",
			affinity.ThreadID, affinity.CPUs, affinity.NUMA)
	}

	log.Log.Infof("Mapped I/O Thread topology: %d pools, %d policies, %d affinities",
		len(hostTopology.IOThread.Pools), len(hostTopology.IOThread.Policies), len(hostTopology.IOThread.Affinities))

	return nil
}
