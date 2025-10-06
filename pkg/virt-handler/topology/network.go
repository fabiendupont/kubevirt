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
	netBasePath = "/sys/class/net"
)

// DiscoverNetworkTopology discovers the network topology of the host
func (td *TopologyDiscovery) DiscoverNetworkTopology() (*NetworkTopology, error) {
	log.Log.Info("Discovering network topology")

	networkTopology := &NetworkTopology{
		Interfaces: []NetworkInterface{},
		Switches:   []NetworkSwitch{},
	}

	// Discover network interfaces
	err := filepath.Walk(netBasePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors, continue walking
		}

		// Look for network interface directories
		if info.IsDir() && path != netBasePath {
			interfaceName := info.Name()
			
			// Skip virtual interfaces and loopback
			if strings.HasPrefix(interfaceName, "lo") || 
			   strings.HasPrefix(interfaceName, "veth") ||
			   strings.HasPrefix(interfaceName, "docker") ||
			   strings.HasPrefix(interfaceName, "br-") {
				return nil
			}

			// Discover network interface information
			netInterface, err := discoverNetworkInterface(interfaceName, path)
			if err != nil {
				log.Log.V(4).Infof("Failed to discover network interface %s: %v", interfaceName, err)
				return nil
			}

			if netInterface != nil {
				networkTopology.Interfaces = append(networkTopology.Interfaces, *netInterface)
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to discover network topology: %w", err)
	}

	// If no interfaces were discovered, create a default one
	if len(networkTopology.Interfaces) == 0 {
		networkTopology = createDefaultNetworkTopology()
	}

	td.networkTopology = networkTopology
	log.Log.Infof("Discovered network topology: %d interfaces, %d switches",
		len(networkTopology.Interfaces), len(networkTopology.Switches))

	return networkTopology, nil
}

// discoverNetworkInterface discovers information about a network interface
func discoverNetworkInterface(interfaceName, interfacePath string) (*NetworkInterface, error) {
	// Read interface information
	interfaceInfo, err := parseNetworkInterfaceInfo(interfacePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse interface info for %s: %w", interfaceName, err)
	}

	// Create network interface
	netInterface := &NetworkInterface{
		Name:   interfaceName,
		NUMA:   interfaceInfo.NUMANode,
		Speed:  interfaceInfo.Speed,
		Driver: interfaceInfo.Driver,
	}

	return netInterface, nil
}

// NetworkInterfaceInfo represents information about a network interface
type NetworkInterfaceInfo struct {
	NUMANode uint32
	Speed    uint64
	Driver   string
}

// parseNetworkInterfaceInfo parses network interface information from sysfs
func parseNetworkInterfaceInfo(interfacePath string) (*NetworkInterfaceInfo, error) {
	info := &NetworkInterfaceInfo{}

	// Get NUMA node
	numaPath := filepath.Join(interfacePath, "device", "numa_node")
	if numaData, err := os.ReadFile(numaPath); err == nil {
		if numaNode, err := strconv.ParseUint(strings.TrimSpace(string(numaData)), 10, 32); err == nil {
			info.NUMANode = uint32(numaNode)
		}
	}

	// Get driver
	driverPath := filepath.Join(interfacePath, "device", "driver")
	if driverData, err := os.ReadFile(driverPath); err == nil {
		info.Driver = strings.TrimSpace(string(driverData))
	} else {
		// Try alternative driver path
		driverPath = filepath.Join(interfacePath, "device", "driver", "name")
		if driverData, err := os.ReadFile(driverPath); err == nil {
			info.Driver = strings.TrimSpace(string(driverData))
		}
	}

	// Get speed
	speedPath := filepath.Join(interfacePath, "speed")
	if speedData, err := os.ReadFile(speedPath); err == nil {
		if speed, err := strconv.ParseUint(strings.TrimSpace(string(speedData)), 10, 64); err == nil {
			info.Speed = speed * 1000000 // Convert Mbps to bps
		}
	} else {
		// Try alternative speed path
		speedPath = filepath.Join(interfacePath, "device", "speed")
		if speedData, err := os.ReadFile(speedPath); err == nil {
			if speed, err := strconv.ParseUint(strings.TrimSpace(string(speedData)), 10, 64); err == nil {
				info.Speed = speed * 1000000 // Convert Mbps to bps
			}
		}
	}

	// If speed is still 0, estimate based on interface type
	if info.Speed == 0 {
		info.Speed = estimateNetworkSpeed(info.Driver)
	}

	return info, nil
}

// estimateNetworkSpeed estimates network speed based on driver type
func estimateNetworkSpeed(driver string) uint64 {
	switch strings.ToLower(driver) {
	case "virtio_net":
		return 10000000000 // 10 Gbps
	case "e1000":
		return 1000000000 // 1 Gbps
	case "e1000e":
		return 1000000000 // 1 Gbps
	case "igb":
		return 1000000000 // 1 Gbps
	case "ixgbe":
		return 10000000000 // 10 Gbps
	case "mlx5_core":
		return 25000000000 // 25 Gbps
	case "mlx4_core":
		return 10000000000 // 10 Gbps
	default:
		return 1000000000 // Default to 1 Gbps
	}
}

// createDefaultNetworkTopology creates a default network topology
func createDefaultNetworkTopology() *NetworkTopology {
	return &NetworkTopology{
		Interfaces: []NetworkInterface{
			{
				Name:   "eth0",
				NUMA:   0,
				Speed:  1000000000, // 1 Gbps
				Driver: "virtio_net",
			},
		},
		Switches: []NetworkSwitch{},
	}
}
