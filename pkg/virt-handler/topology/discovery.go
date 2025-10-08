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

package topology

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/log"
)

// TopologyDiscovery handles discovery of host topology information
type TopologyDiscovery struct {
	// Cache for discovered topology
	cachedTopology *HostTopology
}

// NewTopologyDiscovery creates a new topology discovery instance
func NewTopologyDiscovery() *TopologyDiscovery {
	return &TopologyDiscovery{}
}

// DiscoverHostTopology discovers the complete host topology
func (td *TopologyDiscovery) DiscoverHostTopology() (*HostTopology, error) {
	log.Log.Info("Discovering host topology")

	topology := &HostTopology{}

	// Discover PCIe topology
	pcieTopology, err := td.DiscoverPCIeTopology()
	if err != nil {
		log.Log.Warningf("Failed to discover PCIe topology: %v", err)
	} else {
		topology.PCIe = pcieTopology
	}

	td.cachedTopology = topology
	return topology, nil
}

// DiscoverPCIeTopology discovers PCIe topology from sysfs
func (td *TopologyDiscovery) DiscoverPCIeTopology() (*PCIeTopology, error) {
	log.Log.Info("Discovering PCIe topology")

	topology := &PCIeTopology{
		RootComplexes: []PCIeRootComplex{},
		Switches:      []PCIeSwitch{},
		Bridges:       []PCIeBridge{},
		Expanders:     []PCIeExpander{},
		Devices:       []PCIeDevice{},
	}

	// Discover PCIe devices from /sys/bus/pci/devices
	devices, err := td.discoverPCIeDevices()
	if err != nil {
		return nil, fmt.Errorf("failed to discover PCIe devices: %v", err)
	}

	topology.Devices = devices

	// Build PCIe hierarchy
	if err := td.buildPCIeHierarchy(topology); err != nil {
		log.Log.Warningf("Failed to build PCIe hierarchy: %v", err)
	}

	// Detect PCIe expanders for high-density systems
	if err := td.detectPCIeExpanders(topology); err != nil {
		log.Log.Warningf("Failed to detect PCIe expanders: %v", err)
	}

	log.Log.Infof("Discovered PCIe topology: %d devices, %d root complexes, %d switches, %d bridges, %d expanders",
		len(topology.Devices), len(topology.RootComplexes), len(topology.Switches), len(topology.Bridges), len(topology.Expanders))

	return topology, nil
}

// DiscoverPCIeTopologyForVMI discovers PCIe topology only for devices that will be passed through to the VM
func (td *TopologyDiscovery) DiscoverPCIeTopologyForVMI(vmi *v1.VirtualMachineInstance) (*PCIeTopology, error) {
	log.Log.Info("Discovering PCIe topology for VMI")

	// Extract passed-through devices from VMI specification
	passedThroughDevices := td.extractPassedThroughDevices(vmi)

	if len(passedThroughDevices) == 0 {
		log.Log.Info("No devices to pass through, returning minimal PCIe topology")
		return td.createMinimalPCIeTopology(), nil
	}

	// Discover only the relevant PCIe hierarchy
	topology, err := td.discoverPCIeTopologyForDevices(passedThroughDevices)
	if err != nil {
		return nil, fmt.Errorf("failed to discover PCIe topology for devices: %v", err)
	}

	log.Log.Infof("Discovered PCIe topology for %d passed-through devices", len(passedThroughDevices))
	return topology, nil
}

// extractPassedThroughDevices extracts PCI addresses of devices that will be passed through to the VM
func (td *TopologyDiscovery) extractPassedThroughDevices(vmi *v1.VirtualMachineInstance) []string {
	var deviceAddresses []string

	// Extract from disks with PCI addresses
	for _, disk := range vmi.Spec.Domain.Devices.Disks {
		if disk.Disk != nil && disk.Disk.PciAddress != "" {
			deviceAddresses = append(deviceAddresses, disk.Disk.PciAddress)
		}
	}

	// Extract from interfaces with PCI addresses
	for _, iface := range vmi.Spec.Domain.Devices.Interfaces {
		if iface.PciAddress != "" {
			deviceAddresses = append(deviceAddresses, iface.PciAddress)
		}
	}

	// Extract from GPUs (simplified - would need device manager integration)
	for _, gpu := range vmi.Spec.Domain.Devices.GPUs {
		if gpu.DeviceName != "" {
			// Resolve device name to PCI address
			if pciAddr := td.resolveGPUToPCIAddress(gpu.DeviceName); pciAddr != "" {
				deviceAddresses = append(deviceAddresses, pciAddr)
			}
		}
	}

	log.Log.Infof("Extracted %d passed-through devices: %v", len(deviceAddresses), deviceAddresses)
	return deviceAddresses
}

// discoverPCIeDevices discovers all PCIe devices from sysfs
func (td *TopologyDiscovery) discoverPCIeDevices() ([]PCIeDevice, error) {
	var devices []PCIeDevice

	// Walk through /sys/bus/pci/devices
	err := filepath.Walk("/sys/bus/pci/devices", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Extract PCI address from path
		pciAddr := filepath.Base(path)
		if !td.isValidPCIAddress(pciAddr) {
			return nil
		}

		// Discover device information
		device, err := td.discoverPCIeDevice(pciAddr)
		if err != nil {
			log.Log.Warningf("Failed to discover device %s: %v", pciAddr, err)
			return nil
		}

		devices = append(devices, *device)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk PCI devices: %v", err)
	}

	return devices, nil
}

// discoverPCIeTopologyForDevices discovers PCIe topology only for specific devices
func (td *TopologyDiscovery) discoverPCIeTopologyForDevices(deviceAddresses []string) (*PCIeTopology, error) {
	topology := &PCIeTopology{
		RootComplexes: []PCIeRootComplex{},
		Switches:      []PCIeSwitch{},
		Bridges:       []PCIeBridge{},
		Expanders:     []PCIeExpander{},
		Devices:       []PCIeDevice{},
	}

	// Discover only the specified devices
	for _, deviceAddr := range deviceAddresses {
		device, err := td.discoverPCIeDevice(deviceAddr)
		if err != nil {
			log.Log.Warningf("Failed to discover device %s: %v", deviceAddr, err)
			continue
		}

		// Add device to topology
		topology.Devices = append(topology.Devices, *device)

		// Discover and add the PCIe hierarchy for this device
		if err := td.addDeviceHierarchy(device, topology); err != nil {
			log.Log.Warningf("Failed to add hierarchy for device %s: %v", deviceAddr, err)
		}
	}

	return topology, nil
}

// discoverPCIeDevice discovers information about a specific PCIe device
func (td *TopologyDiscovery) discoverPCIeDevice(pciAddr string) (*PCIeDevice, error) {
	devicePath := filepath.Join("/sys/bus/pci/devices", pciAddr)

	// Read vendor ID
	vendorID, err := td.readSysfsFile(filepath.Join(devicePath, "vendor"))
	if err != nil {
		return nil, fmt.Errorf("failed to read vendor ID: %v", err)
	}

	// Read device ID
	deviceID, err := td.readSysfsFile(filepath.Join(devicePath, "device"))
	if err != nil {
		return nil, fmt.Errorf("failed to read device ID: %v", err)
	}

	// Read device class
	deviceClass, err := td.readSysfsFile(filepath.Join(devicePath, "class"))
	if err != nil {
		return nil, fmt.Errorf("failed to read device class: %v", err)
	}

	// Read NUMA node
	numaNode := uint32(0)
	if numaStr, err := td.readSysfsFile(filepath.Join(devicePath, "numa_node")); err == nil {
		if numa, err := strconv.ParseUint(numaStr, 10, 32); err == nil {
			numaNode = uint32(numa)
		}
	}

	// Estimate bandwidth (simplified heuristic)
	bandwidth := td.estimatePCIeBandwidth(deviceClass)

	device := &PCIeDevice{
		Address:   pciAddr,
		VendorID:  strings.TrimSpace(vendorID),
		DeviceID:  strings.TrimSpace(deviceID),
		Class:     strings.TrimSpace(deviceClass),
		NUMA:      numaNode,
		Bandwidth: bandwidth,
	}

	return device, nil
}

// buildPCIeHierarchy builds the PCIe hierarchy from discovered devices
func (td *TopologyDiscovery) buildPCIeHierarchy(topology *PCIeTopology) error {
	// Group devices by root complex (simplified - use bus number)
	rootComplexMap := make(map[uint32]*PCIeRootComplex)

	for _, device := range topology.Devices {
		// Extract bus number from PCI address
		busNum := td.extractBusNumber(device.Address)
		if busNum == 0 {
			continue
		}

		// Find or create root complex
		rootComplex, exists := rootComplexMap[busNum]
		if !exists {
			rootComplex = &PCIeRootComplex{
				ID:      busNum,
				NUMA:    device.NUMA,
				Devices: []PCIeDevice{},
			}
			rootComplexMap[busNum] = rootComplex
		}

		// Add device to root complex
		rootComplex.Devices = append(rootComplex.Devices, device)
	}

	// Convert map to slice
	for _, rootComplex := range rootComplexMap {
		topology.RootComplexes = append(topology.RootComplexes, *rootComplex)
	}

	return nil
}

// addDeviceHierarchy adds the PCIe hierarchy for a specific device
func (td *TopologyDiscovery) addDeviceHierarchy(device *PCIeDevice, topology *PCIeTopology) error {
	// Find the root complex for this device
	busNum := td.extractBusNumber(device.Address)
	if busNum == 0 {
		return fmt.Errorf("invalid bus number for device %s", device.Address)
	}

	// Find or create root complex
	var rootComplex *PCIeRootComplex
	for i := range topology.RootComplexes {
		if topology.RootComplexes[i].ID == busNum {
			rootComplex = &topology.RootComplexes[i]
			break
		}
	}

	if rootComplex == nil {
		rootComplex = &PCIeRootComplex{
			ID:      busNum,
			NUMA:    device.NUMA,
			Devices: []PCIeDevice{},
		}
		topology.RootComplexes = append(topology.RootComplexes, *rootComplex)
	}

	// Add device to root complex
	rootComplex.Devices = append(rootComplex.Devices, *device)

	return nil
}

// Helper functions

func (td *TopologyDiscovery) isValidPCIAddress(addr string) bool {
	// PCI address format: domain:bus:device.function (e.g., "0000:01:00.0")
	parts := strings.Split(addr, ":")
	if len(parts) != 3 {
		return false
	}

	// Check that the last part has device.function format
	deviceFunc := strings.Split(parts[2], ".")
	return len(deviceFunc) == 2
}

func (td *TopologyDiscovery) extractBusNumber(pciAddr string) uint32 {
	// Extract bus number from PCI address (domain:bus:device.function)
	parts := strings.Split(pciAddr, ":")
	if len(parts) != 3 {
		return 0
	}

	// Parse bus number (second part)
	bus, err := strconv.ParseUint(parts[1], 16, 32)
	if err != nil {
		return 0
	}

	return uint32(bus)
}

func (td *TopologyDiscovery) readSysfsFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (td *TopologyDiscovery) estimatePCIeBandwidth(deviceClass string) uint64 {
	// Simplified bandwidth estimation based on device class
	// This is a heuristic - real implementation would be more sophisticated
	switch {
	case strings.Contains(deviceClass, "0x0300"): // VGA/3D controller (GPU)
		return 8000 // 8 GB/s (PCIe 3.0 x16)
	case strings.Contains(deviceClass, "0x0108"): // Non-volatile memory controller (NVMe)
		return 4000 // 4 GB/s (PCIe 3.0 x8)
	case strings.Contains(deviceClass, "0x0200"): // Ethernet controller
		return 1000 // 1 GB/s (PCIe 3.0 x4)
	default:
		return 500 // 500 MB/s (PCIe 3.0 x1)
	}
}

func (td *TopologyDiscovery) resolveGPUToPCIAddress(deviceName string) string {
	// Simplified GPU resolution - real implementation would query device manager
	// For now, return empty string to indicate no resolution
	log.Log.Infof("GPU device resolution not implemented for device: %s", deviceName)
	return ""
}

func (td *TopologyDiscovery) createMinimalPCIeTopology() *PCIeTopology {
	return &PCIeTopology{
		RootComplexes: []PCIeRootComplex{},
		Switches:      []PCIeSwitch{},
		Bridges:       []PCIeBridge{},
		Expanders:     []PCIeExpander{},
		Devices:       []PCIeDevice{},
	}
}

// detectPCIeExpanders detects PCIe expander buses for high-density systems
func (td *TopologyDiscovery) detectPCIeExpanders(topology *PCIeTopology) error {
	// For high-density systems with complex PCIe configurations,
	// we need to detect when PCIe expanders are present

	// Count devices per root complex to determine if expanders are needed
	deviceCountPerRootComplex := make(map[uint32]int)
	for _, device := range topology.Devices {
		busNum := td.extractBusNumber(device.Address)
		deviceCountPerRootComplex[busNum]++
	}

	// If a root complex has more than 8 devices, it likely needs expanders
	// This is a heuristic - real implementation would be more sophisticated
	for busNum, deviceCount := range deviceCountPerRootComplex {
		if deviceCount > 8 {
			log.Log.Infof("Root complex %d has %d devices, creating PCIe expander", busNum, deviceCount)

			// Create PCIe expander for this root complex
			expander := PCIeExpander{
				ID:      busNum + 100, // Use different ID range for expanders
				NUMA:    0,            // TODO: Determine NUMA from device analysis
				Devices: []PCIeDevice{},
			}

			// Move some devices to the expander
			for i, device := range topology.Devices {
				if td.extractBusNumber(device.Address) == busNum && i >= 8 {
					expander.Devices = append(expander.Devices, device)
				}
			}

			topology.Expanders = append(topology.Expanders, expander)
		}
	}

	return nil
}
