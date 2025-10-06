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
	blockBasePath = "/sys/block"
	nvmeBasePath  = "/sys/class/nvme"
)

// DiscoverStorageTopology discovers the storage topology of the host
func (td *TopologyDiscovery) DiscoverStorageTopology() (*StorageTopology, error) {
	log.Log.Info("Discovering storage topology")

	storageTopology := &StorageTopology{
		Controllers: []StorageController{},
		Namespaces:  []StorageNamespace{},
	}

	// Discover block devices
	err := filepath.Walk(blockBasePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors, continue walking
		}

		// Look for block device directories
		if info.IsDir() && path != blockBasePath {
			deviceName := info.Name()
			
			// Skip virtual devices and loop devices
			if strings.HasPrefix(deviceName, "loop") ||
			   strings.HasPrefix(deviceName, "ram") ||
			   strings.HasPrefix(deviceName, "zram") {
				return nil
			}

			// Discover storage device information
			storageDevice, err := discoverStorageDevice(deviceName, path)
			if err != nil {
				log.Log.V(4).Infof("Failed to discover storage device %s: %v", deviceName, err)
				return nil
			}

			if storageDevice != nil {
				// Add controller if not exists
				controller := findOrCreateController(storageTopology, 0, 0, storageDevice.Type)
				controller.Namespaces = append(controller.Namespaces, storageDevice.ID)
				
				// Add namespace
				storageTopology.Namespaces = append(storageTopology.Namespaces, *storageDevice)
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to discover storage topology: %w", err)
	}

	// Discover NVMe devices
	err = filepath.Walk(nvmeBasePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors, continue walking
		}

		// Look for NVMe device directories
		if info.IsDir() && path != nvmeBasePath {
			deviceName := info.Name()
			
			// Discover NVMe device information
			nvmeDevice, err := discoverNVMeDevice(deviceName, path)
			if err != nil {
				log.Log.V(4).Infof("Failed to discover NVMe device %s: %v", deviceName, err)
				return nil
			}

			if nvmeDevice != nil {
				// Add controller if not exists
				controller := findOrCreateController(storageTopology, 0, 0, "nvme")
				controller.Namespaces = append(controller.Namespaces, nvmeDevice.ID)
				
				// Add namespace
				storageTopology.Namespaces = append(storageTopology.Namespaces, *nvmeDevice)
			}
		}

		return nil
	})

	if err != nil {
		log.Log.V(4).Infof("Failed to discover NVMe devices: %v", err)
	}

	// If no devices were discovered, create a default one
	if len(storageTopology.Controllers) == 0 {
		storageTopology = createDefaultStorageTopology()
	}

	td.storageTopology = storageTopology
	log.Log.Infof("Discovered storage topology: %d controllers, %d namespaces",
		len(storageTopology.Controllers), len(storageTopology.Namespaces))

	return storageTopology, nil
}

// StorageDeviceInfo represents information about a storage device
type StorageDeviceInfo struct {
	ControllerID uint32
	NamespaceID  uint32
	NUMA         uint32
	Type         string
	Size         uint64
}

// discoverStorageDevice discovers information about a storage device
func discoverStorageDevice(deviceName, devicePath string) (*StorageNamespace, error) {
	// Read device information
	deviceInfo, err := parseStorageDeviceInfo(devicePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse device info for %s: %w", deviceName, err)
	}

	// Create storage namespace
	storageNamespace := &StorageNamespace{
		ID:         deviceInfo.NamespaceID,
		Controller: deviceInfo.ControllerID,
		Size:       deviceInfo.Size,
		Type:       deviceInfo.Type,
	}

	return storageNamespace, nil
}

// discoverNVMeDevice discovers information about an NVMe device
func discoverNVMeDevice(deviceName, devicePath string) (*StorageNamespace, error) {
	// Read NVMe device information
	deviceInfo, err := parseNVMeDeviceInfo(devicePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse NVMe device info for %s: %w", deviceName, err)
	}

	// Create storage namespace
	storageNamespace := &StorageNamespace{
		ID:         deviceInfo.NamespaceID,
		Controller: deviceInfo.ControllerID,
		Size:       deviceInfo.Size,
		Type:       "nvme",
	}

	return storageNamespace, nil
}

// parseStorageDeviceInfo parses storage device information from sysfs
func parseStorageDeviceInfo(devicePath string) (*StorageDeviceInfo, error) {
	info := &StorageDeviceInfo{}

	// Get NUMA node
	numaPath := filepath.Join(devicePath, "device", "numa_node")
	if numaData, err := os.ReadFile(numaPath); err == nil {
		if numaNode, err := strconv.ParseUint(strings.TrimSpace(string(numaData)), 10, 32); err == nil {
			info.NUMA = uint32(numaNode)
		}
	}

	// Get device size
	sizePath := filepath.Join(devicePath, "size")
	if sizeData, err := os.ReadFile(sizePath); err == nil {
		if size, err := strconv.ParseUint(strings.TrimSpace(string(sizeData)), 10, 64); err == nil {
			info.Size = size * 512 // Convert sectors to bytes
		}
	}

	// Determine device type
	info.Type = determineStorageType(devicePath)

	// Generate controller and namespace IDs
	info.ControllerID = 0 // For now, assume single controller
	info.NamespaceID = generateNamespaceID(devicePath)

	return info, nil
}

// parseNVMeDeviceInfo parses NVMe device information from sysfs
func parseNVMeDeviceInfo(devicePath string) (*StorageDeviceInfo, error) {
	info := &StorageDeviceInfo{}

	// Get NUMA node
	numaPath := filepath.Join(devicePath, "device", "numa_node")
	if numaData, err := os.ReadFile(numaPath); err == nil {
		if numaNode, err := strconv.ParseUint(strings.TrimSpace(string(numaData)), 10, 32); err == nil {
			info.NUMA = uint32(numaNode)
		}
	}

	// Get device size
	sizePath := filepath.Join(devicePath, "size")
	if sizeData, err := os.ReadFile(sizePath); err == nil {
		if size, err := strconv.ParseUint(strings.TrimSpace(string(sizeData)), 10, 64); err == nil {
			info.Size = size * 512 // Convert sectors to bytes
		}
	}

	// NVMe specific information
	info.Type = "nvme"
	info.ControllerID = 0 // For now, assume single controller
	info.NamespaceID = generateNamespaceID(devicePath)

	return info, nil
}

// determineStorageType determines the storage type based on device path
func determineStorageType(devicePath string) string {
	if strings.Contains(devicePath, "nvme") {
		return "nvme"
	}
	if strings.Contains(devicePath, "virtio") {
		return "virtio"
	}
	if strings.Contains(devicePath, "scsi") {
		return "scsi"
	}
	if strings.Contains(devicePath, "ata") {
		return "ata"
	}
	return "block"
}

// generateNamespaceID generates a unique namespace ID for a device
func generateNamespaceID(devicePath string) uint32 {
	// Simple hash-based ID generation
	hash := 0
	for _, char := range devicePath {
		hash = hash*31 + int(char)
	}
	return uint32(hash % 1000) // Keep IDs reasonable
}

// findOrCreateController finds an existing controller or creates a new one
func findOrCreateController(topology *StorageTopology, controllerID, numa uint32, controllerType string) *StorageController {
	for i := range topology.Controllers {
		if topology.Controllers[i].ID == controllerID {
			return &topology.Controllers[i]
		}
	}

	// Create new controller
	controller := StorageController{
		ID:         controllerID,
		NUMA:       numa,
		Type:       controllerType,
		Namespaces: []uint32{},
	}
	topology.Controllers = append(topology.Controllers, controller)
	return &topology.Controllers[len(topology.Controllers)-1]
}

// createDefaultStorageTopology creates a default storage topology
func createDefaultStorageTopology() *StorageTopology {
	return &StorageTopology{
		Controllers: []StorageController{
			{
				ID:         0,
				NUMA:       0,
				Type:       "virtio",
				Namespaces: []uint32{0},
			},
		},
		Namespaces: []StorageNamespace{
			{
				ID:         0,
				Controller: 0,
				Size:       100 * 1024 * 1024 * 1024, // 100GB
				Type:       "block",
			},
		},
	}
}
