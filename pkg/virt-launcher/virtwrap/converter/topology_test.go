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
	tests := []struct {
		name         string
		vmi          *v1.VirtualMachineInstance
		domain       *api.DomainSpec
		hostTopology *topology.HostTopology
		expectError  bool
	}{
		{
			name: "topology mapping disabled",
			vmi:  &v1.VirtualMachineInstance{},
			domain: &api.DomainSpec{
				Devices: api.Devices{
					Controllers: []api.Controller{},
				},
			},
			hostTopology: &topology.HostTopology{
				PCIe: &topology.PCIeTopology{
					RootComplexes: []topology.PCIeRootComplex{},
					Switches:      []topology.PCIeSwitch{},
					Bridges:       []topology.PCIeBridge{},
					Expanders:     []topology.PCIeExpander{},
					Devices:       []topology.PCIeDevice{},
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
			domain: &api.DomainSpec{
				Devices: api.Devices{
					Controllers: []api.Controller{},
				},
			},
			hostTopology: &topology.HostTopology{
				PCIe: &topology.PCIeTopology{
					RootComplexes: []topology.PCIeRootComplex{
						{
							ID:   1,
							NUMA: 0,
							Devices: []topology.PCIeDevice{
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
					Switches: []topology.PCIeSwitch{
						{
							ID:      2,
							NUMA:    0,
							Devices: []topology.PCIeDevice{},
						},
					},
					Bridges: []topology.PCIeBridge{
						{
							ID:      3,
							NUMA:    0,
							Devices: []topology.PCIeDevice{},
						},
					},
					Expanders: []topology.PCIeExpander{},
					Devices: []topology.PCIeDevice{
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
			err := MapTopology(test.vmi, test.domain, test.hostTopology)
			if test.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !test.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			// Verify controllers were added when topology mapping is enabled
			if topology.ShouldMapTopology(test.vmi) && test.hostTopology.PCIe != nil {
				expectedControllers := len(test.hostTopology.PCIe.RootComplexes) +
					len(test.hostTopology.PCIe.Switches) +
					len(test.hostTopology.PCIe.Bridges) +
					len(test.hostTopology.PCIe.Expanders)

				if len(test.domain.Devices.Controllers) != expectedControllers {
					t.Errorf("Expected %d controllers, got %d",
						expectedControllers, len(test.domain.Devices.Controllers))
				}
			}
		})
	}
}

func TestMapPCIeTopology(t *testing.T) {
	tests := []struct {
		name         string
		vmi          *v1.VirtualMachineInstance
		domain       *api.DomainSpec
		hostTopology *topology.HostTopology
		expectError  bool
	}{
		{
			name: "no PCIe topology",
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
			domain: &api.DomainSpec{
				Devices: api.Devices{
					Controllers: []api.Controller{},
				},
			},
			hostTopology: &topology.HostTopology{
				PCIe: nil,
			},
			expectError: false,
		},
		{
			name: "PCIe topology with root complexes",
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
			domain: &api.DomainSpec{
				Devices: api.Devices{
					Controllers: []api.Controller{},
				},
			},
			hostTopology: &topology.HostTopology{
				PCIe: &topology.PCIeTopology{
					RootComplexes: []topology.PCIeRootComplex{
						{
							ID:      1,
							NUMA:    0,
							Devices: []topology.PCIeDevice{},
						},
						{
							ID:      2,
							NUMA:    1,
							Devices: []topology.PCIeDevice{},
						},
					},
					Switches:  []topology.PCIeSwitch{},
					Bridges:   []topology.PCIeBridge{},
					Expanders: []topology.PCIeExpander{},
					Devices:   []topology.PCIeDevice{},
				},
			},
			expectError: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := mapPCIeTopology(test.vmi, test.domain, test.hostTopology)
			if test.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !test.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}
