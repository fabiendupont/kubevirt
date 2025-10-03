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

	"kubevirt.io/client-go/log"
)

const (
	pciBasePath = "/sys/bus/pci/devices"
)

// DiscoverPCIeTopology discovers the PCIe topology of the host
func (td *TopologyDiscovery) DiscoverPCIeTopology() (*PCIeTopology, error) {
	log.Log.Info("Discovering PCIe topology")

	pcieTopology := &PCIeTopology{
		RootComplexes: []PCIeRootComplex{},
		Switches:      []PCIeSwitch{},
		Bridges:       []PCIeBridge{},
	}

	// Discover PCIe devices and their topology
	err := filepath.Walk(pciBasePath, func(path string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}

		// Parse PCI address from directory name
		pciAddress := info.Name()
		if !isValidPCIAddress(pciAddress) {
			return nil
		}

		// Get device information
		deviceInfo, err := getPCIDeviceInfo(path, pciAddress)
		if err != nil {
			log.Log.V(4).Infof("Failed to get device info for %s: %v", pciAddress, err)
			return nil
		}

		// Determine device type and add to appropriate topology
		switch deviceInfo.DeviceClass {
		case "0600": // Host bridge (root complex)
			rootComplex := PCIeRootComplex{
				ID:      deviceInfo.ID,
				NUMA:    deviceInfo.NUMANode,
				Devices: []string{pciAddress},
			}
			pcieTopology.RootComplexes = append(pcieTopology.RootComplexes, rootComplex)
		case "0604": // PCIe switch
			switchDevice := PCIeSwitch{
				ID:      deviceInfo.ID,
				NUMA:    deviceInfo.NUMANode,
				Devices: []string{pciAddress},
			}
			pcieTopology.Switches = append(pcieTopology.Switches, switchDevice)
		case "0601": // PCIe bridge
			bridge := PCIeBridge{
				ID:      deviceInfo.ID,
				NUMA:    deviceInfo.NUMANode,
				Devices: []string{pciAddress},
			}
			pcieTopology.Bridges = append(pcieTopology.Bridges, bridge)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to discover PCIe topology: %w", err)
	}

	td.pcieTopology = pcieTopology
	log.Log.Infof("Discovered PCIe topology: %d root complexes, %d switches, %d bridges",
		len(pcieTopology.RootComplexes), len(pcieTopology.Switches), len(pcieTopology.Bridges))

	return pcieTopology, nil
}

// PCIDeviceInfo represents information about a PCI device
type PCIDeviceInfo struct {
	ID          uint32
	NUMANode    uint32
	DeviceClass string
	Bandwidth   uint64
}

// getPCIDeviceInfo extracts device information from sysfs
func getPCIDeviceInfo(devicePath, pciAddress string) (*PCIDeviceInfo, error) {
	info := &PCIDeviceInfo{}

	// Parse PCI address to get device ID
	parts := strings.Split(pciAddress, ":")
	if len(parts) >= 3 {
		if id, err := strconv.ParseUint(parts[2], 16, 32); err == nil {
			info.ID = uint32(id)
		}
	}

	// Get NUMA node
	numaPath := filepath.Join(devicePath, "numa_node")
	if numaData, err := os.ReadFile(numaPath); err == nil {
		if numaNode, err := strconv.ParseUint(strings.TrimSpace(string(numaData)), 10, 32); err == nil {
			info.NUMANode = uint32(numaNode)
		}
	}

	// Get device class
	classPath := filepath.Join(devicePath, "class")
	if classData, err := os.ReadFile(classPath); err == nil {
		info.DeviceClass = strings.TrimSpace(string(classData))
	}

	// Estimate bandwidth based on PCIe generation and lanes
	// This is a simplified estimation - real implementation would parse
	// PCIe capability registers for accurate bandwidth information
	info.Bandwidth = estimatePCIeBandwidth(pciAddress)

	return info, nil
}

// isValidPCIAddress checks if the given string is a valid PCI address
func isValidPCIAddress(address string) bool {
	// PCI addresses are typically in format: domain:bus:device.function
	// e.g., "0000:00:01.0"
	parts := strings.Split(address, ":")
	if len(parts) != 3 {
		return false
	}

	deviceParts := strings.Split(parts[2], ".")
	if len(deviceParts) != 2 {
		return false
	}

	// Check if all parts are valid hex numbers
	for _, part := range []string{parts[0], parts[1], deviceParts[0], deviceParts[1]} {
		if _, err := strconv.ParseUint(part, 16, 32); err != nil {
			return false
		}
	}

	return true
}

// estimatePCIeBandwidth provides a rough estimate of PCIe bandwidth
// Real implementation would parse PCIe capability registers
func estimatePCIeBandwidth(pciAddress string) uint64 {
	// Default to PCIe 3.0 x16 bandwidth (roughly 16 GB/s)
	// This is a placeholder - real implementation would be more sophisticated
	return 16 * 1024 * 1024 * 1024 // 16 GB/s in bytes
}
