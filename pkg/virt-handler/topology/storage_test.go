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
	"testing"
)

func TestDetermineStorageType(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{"nvme path", "/sys/block/nvme0n1", "nvme"},
		{"virtio path", "/sys/block/vda", "block"},
		{"scsi path", "/sys/block/sda", "block"},
		{"ata path", "/sys/block/hda", "block"},
		{"unknown path", "/sys/block/xda", "block"},
		{"empty path", "", "block"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := determineStorageType(tt.path)
			if result != tt.expected {
				t.Errorf("determineStorageType(%s) = %s, expected %s", tt.path, result, tt.expected)
			}
		})
	}
}

func TestGenerateNamespaceID(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected uint32
	}{
		{"simple path", "/sys/block/sda", 0},
		{"nvme path", "/sys/block/nvme0n1", 0},
		{"different path", "/sys/block/vda", 0},
		{"empty path", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateNamespaceID(tt.path)
			if result != tt.expected {
				t.Errorf("generateNamespaceID(%s) = %d, expected %d", tt.path, result, tt.expected)
			}
		})
	}
}

func TestFindOrCreateController(t *testing.T) {
	topology := &StorageTopology{
		Controllers: []StorageController{},
		Namespaces:  []StorageNamespace{},
	}

	// Test creating first controller
	controller1 := findOrCreateController(topology, 0, 0, "nvme")
	if controller1 == nil {
		t.Error("Controller should not be nil")
	}
	if len(topology.Controllers) != 1 {
		t.Errorf("Expected 1 controller, got %d", len(topology.Controllers))
	}
	if controller1.ID != 0 {
		t.Errorf("Expected controller ID 0, got %d", controller1.ID)
	}
	if controller1.Type != "nvme" {
		t.Errorf("Expected controller type 'nvme', got '%s'", controller1.Type)
	}

	// Test finding existing controller
	controller2 := findOrCreateController(topology, 0, 0, "nvme")
	if controller2 == nil {
		t.Error("Controller should not be nil")
	}
	if len(topology.Controllers) != 1 {
		t.Errorf("Expected 1 controller, got %d", len(topology.Controllers))
	}
	if controller1 != controller2 {
		t.Error("Should return the same controller instance")
	}

	// Test creating second controller
	controller3 := findOrCreateController(topology, 1, 1, "scsi")
	if controller3 == nil {
		t.Error("Controller should not be nil")
	}
	if len(topology.Controllers) != 2 {
		t.Errorf("Expected 2 controllers, got %d", len(topology.Controllers))
	}
	if controller3.ID != 1 {
		t.Errorf("Expected controller ID 1, got %d", controller3.ID)
	}
	if controller3.Type != "scsi" {
		t.Errorf("Expected controller type 'scsi', got '%s'", controller3.Type)
	}
}

func TestCreateDefaultStorageTopology(t *testing.T) {
	topology := createDefaultStorageTopology()

	// Verify controllers
	if len(topology.Controllers) != 1 {
		t.Errorf("Expected 1 controller, got %d", len(topology.Controllers))
	}
	if topology.Controllers[0].ID != 0 {
		t.Errorf("Expected controller ID 0, got %d", topology.Controllers[0].ID)
	}
	if topology.Controllers[0].NUMA != 0 {
		t.Errorf("Expected NUMA node 0, got %d", topology.Controllers[0].NUMA)
	}
	if topology.Controllers[0].Type != "virtio" {
		t.Errorf("Expected controller type 'virtio', got '%s'", topology.Controllers[0].Type)
	}
	if len(topology.Controllers[0].Namespaces) != 1 {
		t.Errorf("Expected 1 namespace, got %d", len(topology.Controllers[0].Namespaces))
	}

	// Verify namespaces
	if len(topology.Namespaces) != 1 {
		t.Errorf("Expected 1 namespace, got %d", len(topology.Namespaces))
	}
	if topology.Namespaces[0].ID != 0 {
		t.Errorf("Expected namespace ID 0, got %d", topology.Namespaces[0].ID)
	}
	if topology.Namespaces[0].Controller != 0 {
		t.Errorf("Expected controller 0, got %d", topology.Namespaces[0].Controller)
	}
	expectedSize := uint64(100 * 1024 * 1024 * 1024) // 100GB
	if topology.Namespaces[0].Size != expectedSize {
		t.Errorf("Expected namespace size %d, got %d", expectedSize, topology.Namespaces[0].Size)
	}
	if topology.Namespaces[0].Type != "block" {
		t.Errorf("Expected namespace type 'block', got '%s'", topology.Namespaces[0].Type)
	}
}

func TestDiscoverStorageTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Test that discovery works (even if it returns default data)
	storageTopology, err := td.DiscoverStorageTopology()
	if err != nil {
		t.Errorf("DiscoverStorageTopology() failed: %v", err)
	}

	// Verify that topology was discovered
	if storageTopology == nil {
		t.Error("Storage topology should not be nil")
		return
	}

	// Verify that controllers exist
	if storageTopology.Controllers == nil {
		t.Error("Storage controllers should not be nil")
	}
	if len(storageTopology.Controllers) == 0 {
		t.Error("At least one storage controller should be discovered")
	}

	// Verify that namespaces exist
	if storageTopology.Namespaces == nil {
		t.Error("Storage namespaces should not be nil")
	}
	if len(storageTopology.Namespaces) == 0 {
		t.Error("At least one storage namespace should be discovered")
	}
}

func TestGetStorageTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Initially should be nil
	if td.GetStorageTopology() != nil {
		t.Error("Storage topology should be nil initially")
	}

	// After discovery, should return the discovered topology
	_, err := td.DiscoverStorageTopology()
	if err != nil {
		t.Fatalf("DiscoverStorageTopology() failed: %v", err)
	}

	storageTopology := td.GetStorageTopology()
	if storageTopology == nil {
		t.Error("Storage topology should be available after discovery")
	}
}
