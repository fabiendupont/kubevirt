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
	"testing"

	v1 "kubevirt.io/api/core/v1"

	"kubevirt.io/kubevirt/pkg/virt-handler/topology"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

func TestMapTopology(t *testing.T) {
	// Create a VMI with topology mapping enabled
	vmi := &v1.VirtualMachineInstance{
		Spec: v1.VirtualMachineInstanceSpec{
			Domain: v1.DomainSpec{
				Topology: &v1.Topology{
					Mapping: &v1.TopologyMapping{
						Enabled: true,
					},
				},
				CPU: &v1.CPU{
					Cores: 4,
				},
			},
		},
	}

	// Create host topology
	hostTopology := &topology.HostTopology{
		CPU: &topology.CPUTopology{
			Sockets: 2,
			Cores:   2,
			Threads: 1,
		},
		NUMA: &topology.NUMATopology{
			Cells: []topology.NUMACell{
				{
					ID:     0,
					CPUs:   []uint32{0, 1},
					Memory: 2048,
				},
				{
					ID:     1,
					CPUs:   []uint32{2, 3},
					Memory: 2048,
				},
			},
		},
		PCIe: &topology.PCIeTopology{
			RootComplexes: []topology.PCIeRootComplex{
				{
					ID:      0,
					NUMA:    0,
					Devices: []string{"0000:00:00.0"},
				},
			},
			Switches: []topology.PCIeSwitch{},
			Bridges:  []topology.PCIeBridge{},
		},
		Cache: &topology.CacheTopology{
			Levels: []topology.CacheLevel{
				{
					Level:         1,
					Type:          "unified",
					Size:          32 * 1024, // 32KB
					LineSize:      64,
					Associativity: "4-way associative",
					Policy:        "write-back",
					SharedBy:      []uint32{0, 1},
					NUMA:          0,
				},
				{
					Level:         2,
					Type:          "unified",
					Size:          256 * 1024, // 256KB
					LineSize:      64,
					Associativity: "8-way associative",
					Policy:        "write-back",
					SharedBy:      []uint32{0, 1, 2, 3},
					NUMA:          0,
				},
			},
		},
	}

	// Create domain spec
	domain := &api.DomainSpec{
		CPU: api.CPU{},
	}

	// Test topology mapping
	err := MapTopology(vmi, domain, hostTopology)
	if err != nil {
		t.Fatalf("MapTopology() failed: %v", err)
	}

	// Verify CPU topology was mapped
	if domain.CPU.Topology == nil {
		t.Error("CPU topology should be set")
	}
	if domain.CPU.Topology.Sockets != 2 {
		t.Errorf("Expected 2 sockets, got %d", domain.CPU.Topology.Sockets)
	}
	if domain.CPU.Topology.Cores != 2 {
		t.Errorf("Expected 2 cores, got %d", domain.CPU.Topology.Cores)
	}

	// Verify NUMA topology was mapped
	if domain.CPU.NUMA == nil {
		t.Error("NUMA topology should be set")
	}
	if len(domain.CPU.NUMA.Cells) != 2 {
		t.Errorf("Expected 2 NUMA cells, got %d", len(domain.CPU.NUMA.Cells))
	}

	// Verify PCIe topology was mapped
	if len(domain.Devices.Controllers) == 0 {
		t.Error("PCIe controllers should be set")
	}

	// Verify cache topology was mapped
	if domain.CPU.Cache == nil {
		t.Error("CPU cache should be set")
	}
	if domain.CPU.Cache.Level != 1 {
		t.Errorf("Expected cache level 1, got %d", domain.CPU.Cache.Level)
	}
	if domain.CPU.Cache.Mode != "passthrough" {
		t.Errorf("Expected cache mode 'passthrough', got '%s'", domain.CPU.Cache.Mode)
	}
}

func TestMapTopologyDisabled(t *testing.T) {
	// Create a VMI with topology mapping disabled
	vmi := &v1.VirtualMachineInstance{
		Spec: v1.VirtualMachineInstanceSpec{
			Domain: v1.DomainSpec{
				Topology: &v1.Topology{
					Mapping: &v1.TopologyMapping{
						Enabled: false,
					},
				},
			},
		},
	}

	// Create host topology
	hostTopology := &topology.HostTopology{
		CPU: &topology.CPUTopology{
			Sockets: 2,
			Cores:   2,
		},
	}

	// Create domain spec
	domain := &api.DomainSpec{
		CPU: api.CPU{},
	}

	// Test topology mapping (should be skipped)
	err := MapTopology(vmi, domain, hostTopology)
	if err != nil {
		t.Fatalf("MapTopology() failed: %v", err)
	}

	// Verify CPU topology was not mapped
	if domain.CPU.Topology != nil {
		t.Error("CPU topology should not be set when mapping is disabled")
	}
}

func TestMapPCIeTopology(t *testing.T) {
	// Create a VMI with topology mapping enabled
	vmi := &v1.VirtualMachineInstance{
		Spec: v1.VirtualMachineInstanceSpec{
			Domain: v1.DomainSpec{
				Topology: &v1.Topology{
					Mapping: &v1.TopologyMapping{
						Enabled: true,
					},
				},
			},
		},
	}

	// Create host topology with PCIe components
	hostTopology := &topology.HostTopology{
		PCIe: &topology.PCIeTopology{
			RootComplexes: []topology.PCIeRootComplex{
				{
					ID:      0,
					NUMA:    0,
					Devices: []string{"0000:00:00.0"},
				},
			},
			Switches: []topology.PCIeSwitch{
				{
					ID:      1,
					NUMA:    0,
					Devices: []string{"0000:01:00.0"},
				},
			},
			Bridges: []topology.PCIeBridge{
				{
					ID:      2,
					NUMA:    1,
					Devices: []string{"0000:02:00.0"},
				},
			},
		},
	}

	// Create domain spec
	domain := &api.DomainSpec{
		CPU: api.CPU{},
		Devices: api.Devices{
			Controllers: []api.Controller{},
		},
	}

	// Test PCIe topology mapping
	err := MapTopology(vmi, domain, hostTopology)
	if err != nil {
		t.Fatalf("MapTopology() failed: %v", err)
	}

	// Verify PCIe controllers were mapped
	if len(domain.Devices.Controllers) != 3 {
		t.Errorf("Expected 3 PCIe controllers, got %d", len(domain.Devices.Controllers))
	}

	// Verify root complex controller
	rootController := domain.Devices.Controllers[0]
	if rootController.Model != "pcie-root" {
		t.Errorf("Expected pcie-root model, got %s", rootController.Model)
	}
	if rootController.Address.Bus != "0x00" {
		t.Errorf("Expected bus 0x00, got %s", rootController.Address.Bus)
	}

	// Verify switch controller
	switchController := domain.Devices.Controllers[1]
	if switchController.Model != "pcie-switch-upstream-port" {
		t.Errorf("Expected pcie-switch-upstream-port model, got %s", switchController.Model)
	}
	if switchController.Address.Bus != "0x01" {
		t.Errorf("Expected bus 0x01, got %s", switchController.Address.Bus)
	}

	// Verify bridge controller
	bridgeController := domain.Devices.Controllers[2]
	if bridgeController.Model != "pcie-to-pci-bridge" {
		t.Errorf("Expected pcie-to-pci-bridge model, got %s", bridgeController.Model)
	}
	if bridgeController.Address.Bus != "0x02" {
		t.Errorf("Expected bus 0x02, got %s", bridgeController.Address.Bus)
	}
}

func TestMapCacheTopology(t *testing.T) {
	// Create a VMI with topology mapping enabled
	vmi := &v1.VirtualMachineInstance{
		Spec: v1.VirtualMachineInstanceSpec{
			Domain: v1.DomainSpec{
				Topology: &v1.Topology{
					Mapping: &v1.TopologyMapping{
						Enabled: true,
					},
				},
			},
		},
	}

	// Create host topology with cache components
	hostTopology := &topology.HostTopology{
		Cache: &topology.CacheTopology{
			Levels: []topology.CacheLevel{
				{
					Level:         1,
					Type:          "unified",
					Size:          32 * 1024, // 32KB
					LineSize:      64,
					Associativity: "4-way associative",
					Policy:        "write-back",
					SharedBy:      []uint32{0, 1},
					NUMA:          0,
				},
				{
					Level:         2,
					Type:          "unified",
					Size:          256 * 1024, // 256KB
					LineSize:      64,
					Associativity: "8-way associative",
					Policy:        "write-through",
					SharedBy:      []uint32{0, 1, 2, 3},
					NUMA:          0,
				},
				{
					Level:         3,
					Type:          "unified",
					Size:          8 * 1024 * 1024, // 8MB
					LineSize:      64,
					Associativity: "16-way associative",
					Policy:        "write-back",
					SharedBy:      []uint32{0, 1, 2, 3, 4, 5, 6, 7},
					NUMA:          0,
				},
			},
		},
	}

	// Create domain spec
	domain := &api.DomainSpec{
		CPU: api.CPU{},
	}

	// Test cache topology mapping
	err := MapTopology(vmi, domain, hostTopology)
	if err != nil {
		t.Fatalf("MapTopology() failed: %v", err)
	}

	// Verify cache configuration was mapped
	if domain.CPU.Cache == nil {
		t.Error("CPU cache should be set")
	}
	if domain.CPU.Cache.Level != 1 {
		t.Errorf("Expected cache level 1, got %d", domain.CPU.Cache.Level)
	}
	if domain.CPU.Cache.Mode != "passthrough" {
		t.Errorf("Expected cache mode 'passthrough', got '%s'", domain.CPU.Cache.Mode)
	}
}

func TestMapCacheMode(t *testing.T) {
	tests := []struct {
		name      string
		cacheType string
		policy    string
		expected  string
	}{
		{
			name:      "unified write-back",
			cacheType: "unified",
			policy:    "write-back",
			expected:  "passthrough",
		},
		{
			name:      "unified write-through",
			cacheType: "unified",
			policy:    "write-through",
			expected:  "emulate",
		},
		{
			name:      "data cache",
			cacheType: "data",
			policy:    "write-back",
			expected:  "emulate",
		},
		{
			name:      "instruction cache",
			cacheType: "instruction",
			policy:    "write-back",
			expected:  "emulate",
		},
		{
			name:      "unknown type",
			cacheType: "unknown",
			policy:    "write-back",
			expected:  "emulate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapCacheMode(tt.cacheType, tt.policy)
			if result != tt.expected {
				t.Errorf("mapCacheMode(%s, %s) = %s, expected %s",
					tt.cacheType, tt.policy, result, tt.expected)
			}
		})
	}
}

func TestMapMemoryTopology(t *testing.T) {
	// Create a VMI with topology mapping enabled
	vmi := &v1.VirtualMachineInstance{
		Spec: v1.VirtualMachineInstanceSpec{
			Domain: v1.DomainSpec{
				Topology: &v1.Topology{
					Mapping: &v1.TopologyMapping{
						Enabled: true,
					},
				},
			},
		},
	}

	// Create host topology with memory components
	hostTopology := &topology.HostTopology{
		Memory: &topology.MemoryTopology{
			Controllers: []topology.MemoryController{
				{
					ID:       0,
					NUMA:     0,
					Channels: []uint32{0, 1},
				},
			},
			Channels: []topology.MemoryChannel{
				{
					ID:         0,
					Controller: 0,
					Ranks:      []uint32{0},
				},
				{
					ID:         1,
					Controller: 0,
					Ranks:      []uint32{1},
				},
			},
			Ranks: []topology.MemoryRank{
				{
					ID:      0,
					Channel: 0,
					Size:    2 * 1024 * 1024 * 1024, // 2GB
				},
				{
					ID:      1,
					Channel: 1,
					Size:    2 * 1024 * 1024 * 1024, // 2GB
				},
			},
		},
	}

	// Create domain spec with NUMA topology
	domain := &api.DomainSpec{
		CPU: api.CPU{
			NUMA: &api.NUMA{
				Cells: []api.NUMACell{
					{
						ID:     "0",
						CPUs:   "0-1",
						Memory: 4 * 1024 * 1024 * 1024, // 4GB
						Unit:   "bytes",
					},
				},
			},
		},
	}

	// Test memory topology mapping
	err := MapTopology(vmi, domain, hostTopology)
	if err != nil {
		t.Fatalf("MapTopology() failed: %v", err)
	}

	// Verify memory backing was configured
	if domain.MemoryBacking == nil {
		t.Error("Memory backing should be set")
	}
	if domain.MemoryBacking.Allocation == nil {
		t.Error("Memory allocation should be set")
	}
	if domain.MemoryBacking.Allocation.Mode != "immediate" {
		t.Errorf("Expected memory allocation mode 'immediate', got '%s'", domain.MemoryBacking.Allocation.Mode)
	}
}

func TestMapNetworkTopology(t *testing.T) {
	// Create a VMI with topology mapping enabled
	vmi := &v1.VirtualMachineInstance{
		Spec: v1.VirtualMachineInstanceSpec{
			Domain: v1.DomainSpec{
				Topology: &v1.Topology{
					Mapping: &v1.TopologyMapping{
						Enabled: true,
					},
				},
			},
		},
	}

	// Create host topology with network components
	hostTopology := &topology.HostTopology{
		Network: &topology.NetworkTopology{
			Interfaces: []topology.NetworkInterface{
				{
					Name:   "eth0",
					NUMA:   0,
					Speed:  1000000000, // 1 Gbps
					Driver: "virtio_net",
				},
				{
					Name:   "eth1",
					NUMA:   1,
					Speed:  10000000000, // 10 Gbps
					Driver: "ixgbe",
				},
			},
			Switches: []topology.NetworkSwitch{},
		},
	}

	// Create domain spec with network interfaces
	domain := &api.DomainSpec{
		Devices: api.Devices{
			Interfaces: []api.Interface{
				{
					Source: api.InterfaceSource{
						Network: "eth0",
					},
				},
				{
					Source: api.InterfaceSource{
						Network: "eth1",
					},
				},
			},
		},
	}

	// Test network topology mapping
	err := MapTopology(vmi, domain, hostTopology)
	if err != nil {
		t.Fatalf("MapTopology() failed: %v", err)
	}

	// Network topology mapping is primarily informational
	// The actual mapping happens through interface configuration
	// This test verifies that the mapping function doesn't fail
}

func TestMapStorageTopology(t *testing.T) {
	// Create a VMI with topology mapping enabled
	vmi := &v1.VirtualMachineInstance{
		Spec: v1.VirtualMachineInstanceSpec{
			Domain: v1.DomainSpec{
				Topology: &v1.Topology{
					Mapping: &v1.TopologyMapping{
						Enabled: true,
					},
				},
			},
		},
	}

	// Create host topology with storage components
	hostTopology := &topology.HostTopology{
		Storage: &topology.StorageTopology{
			Controllers: []topology.StorageController{
				{
					ID:         0,
					NUMA:       0,
					Type:       "nvme",
					Namespaces: []uint32{0, 1},
				},
			},
			Namespaces: []topology.StorageNamespace{
				{
					ID:         0,
					Controller: 0,
					Size:       500 * 1024 * 1024 * 1024, // 500GB
					Type:       "nvme",
				},
				{
					ID:         1,
					Controller: 0,
					Size:       1 * 1024 * 1024 * 1024 * 1024, // 1TB
					Type:       "nvme",
				},
			},
		},
	}

	// Create domain spec with storage disks
	domain := &api.DomainSpec{
		Devices: api.Devices{
			Disks: []api.Disk{
				{
					Type: "file",
				},
				{
					Type: "block",
				},
			},
		},
	}

	// Test storage topology mapping
	err := MapTopology(vmi, domain, hostTopology)
	if err != nil {
		t.Fatalf("MapTopology() failed: %v", err)
	}

	// Storage topology mapping is primarily informational
	// The actual mapping happens through disk configuration
	// This test verifies that the mapping function doesn't fail
}
