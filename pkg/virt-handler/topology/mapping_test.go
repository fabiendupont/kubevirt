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

	v1 "kubevirt.io/api/core/v1"
)

func TestShouldMapTopology(t *testing.T) {
	tests := []struct {
		name     string
		vmi      *v1.VirtualMachineInstance
		expected bool
	}{
		{
			name:     "topology mapping disabled",
			vmi:      &v1.VirtualMachineInstance{},
			expected: false,
		},
		{
			name: "topology mapping enabled",
			vmi: &v1.VirtualMachineInstance{
				Spec: v1.VirtualMachineInstanceSpec{
					Domain: v1.DomainSpec{
						Topology: &v1.Topology{
							Mapping: &v1.TopologyMapping{
								Enabled: true,
							},
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "topology mapping disabled explicitly",
			vmi: &v1.VirtualMachineInstance{
				Spec: v1.VirtualMachineInstanceSpec{
					Domain: v1.DomainSpec{
						Topology: &v1.Topology{
							Mapping: &v1.TopologyMapping{
								Enabled: false,
							},
						},
					},
				},
			},
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := ShouldMapTopology(test.vmi)
			if result != test.expected {
				t.Errorf("Expected %v, got %v", test.expected, result)
			}
		})
	}
}

func TestMapTopology(t *testing.T) {
	tests := []struct {
		name         string
		vmi          *v1.VirtualMachineInstance
		hostTopology *HostTopology
		expectError  bool
	}{
		{
			name: "topology mapping disabled",
			vmi:  &v1.VirtualMachineInstance{},
			hostTopology: &HostTopology{
				PCIe: &PCIeTopology{
					RootComplexes: []PCIeRootComplex{},
					Switches:      []PCIeSwitch{},
					Bridges:       []PCIeBridge{},
					Expanders:     []PCIeExpander{},
					Devices:       []PCIeDevice{},
				},
			},
			expectError: false,
		},
		{
			name: "topology mapping enabled with PCIe topology",
			vmi: &v1.VirtualMachineInstance{
				Spec: v1.VirtualMachineInstanceSpec{
					Domain: v1.DomainSpec{
						Topology: &v1.Topology{
							Mapping: &v1.TopologyMapping{
								Enabled: true,
							},
						},
					},
				},
			},
			hostTopology: &HostTopology{
				PCIe: &PCIeTopology{
					RootComplexes: []PCIeRootComplex{
						{
							ID:   1,
							NUMA: 0,
							Devices: []PCIeDevice{
								{
									Address:   "0000:01:00.0",
									VendorID:  "0x10de",
									DeviceID:  "0x1b80",
									Class:     "0x0300",
									NUMA:      0,
									Bandwidth: 8000,
								},
							},
						},
					},
					Switches:  []PCIeSwitch{},
					Bridges:   []PCIeBridge{},
					Expanders: []PCIeExpander{},
					Devices: []PCIeDevice{
						{
							Address:   "0000:01:00.0",
							VendorID:  "0x10de",
							DeviceID:  "0x1b80",
							Class:     "0x0300",
							NUMA:      0,
							Bandwidth: 8000,
						},
					},
				},
			},
			expectError: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := MapTopology(test.vmi, test.hostTopology)
			if test.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !test.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestIsValidPCIAddress(t *testing.T) {
	td := &TopologyDiscovery{}

	tests := []struct {
		address  string
		expected bool
	}{
		{"0000:00:01.0", true},
		{"0000:01:00.0", true},
		{"0000:ff:ff.f", true},
		{"0000:00:01", false},
		{"00:01.0", false},
		{"invalid", false},
		{"", false},
	}

	for _, test := range tests {
		t.Run(test.address, func(t *testing.T) {
			result := td.isValidPCIAddress(test.address)
			if result != test.expected {
				t.Errorf("Expected %v for address %s, got %v", test.expected, test.address, result)
			}
		})
	}
}

func TestExtractBusNumber(t *testing.T) {
	td := &TopologyDiscovery{}

	tests := []struct {
		address  string
		expected uint32
	}{
		{"0000:00:01.0", 0},
		{"0000:01:00.0", 1},
		{"0000:ff:00.0", 255},
		{"0000:00:01", 0}, // Invalid format, should return 0
		{"invalid", 0},
	}

	for _, test := range tests {
		t.Run(test.address, func(t *testing.T) {
			result := td.extractBusNumber(test.address)
			if result != test.expected {
				t.Errorf("Expected %d for address %s, got %d", test.expected, test.address, result)
			}
		})
	}
}

func TestEstimatePCIeBandwidth(t *testing.T) {
	td := &TopologyDiscovery{}

	tests := []struct {
		deviceClass string
		expected    uint64
	}{
		{"0x0300", 8000}, // VGA/3D controller (GPU)
		{"0x0108", 4000}, // Non-volatile memory controller (NVMe)
		{"0x0200", 1000}, // Ethernet controller
		{"0x0000", 500},  // Unknown device
		{"", 500},        // Empty class
	}

	for _, test := range tests {
		t.Run(test.deviceClass, func(t *testing.T) {
			result := td.estimatePCIeBandwidth(test.deviceClass)
			if result != test.expected {
				t.Errorf("Expected %d for class %s, got %d", test.expected, test.deviceClass, result)
			}
		})
	}
}

func TestDetectPCIeExpanders(t *testing.T) {
	td := &TopologyDiscovery{}

	tests := []struct {
		name     string
		topology *PCIeTopology
		expected int // Expected number of expanders
	}{
		{
			name: "no devices",
			topology: &PCIeTopology{
				Devices: []PCIeDevice{},
			},
			expected: 0,
		},
		{
			name: "few devices per root complex",
			topology: &PCIeTopology{
				Devices: []PCIeDevice{
					{Address: "0000:01:00.0"},
					{Address: "0000:01:01.0"},
					{Address: "0000:01:02.0"},
				},
			},
			expected: 0,
		},
		{
			name: "many devices per root complex (high-density scenario)",
			topology: &PCIeTopology{
				Devices: []PCIeDevice{
					{Address: "0000:01:00.0"},
					{Address: "0000:01:01.0"},
					{Address: "0000:01:02.0"},
					{Address: "0000:01:03.0"},
					{Address: "0000:01:04.0"},
					{Address: "0000:01:05.0"},
					{Address: "0000:01:06.0"},
					{Address: "0000:01:07.0"},
					{Address: "0000:01:08.0"}, // 9th device - should trigger expander
					{Address: "0000:01:09.0"}, // 10th device
				},
			},
			expected: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := td.detectPCIeExpanders(test.topology)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if len(test.topology.Expanders) != test.expected {
				t.Errorf("Expected %d expanders, got %d", test.expected, len(test.topology.Expanders))
			}
		})
	}
}
