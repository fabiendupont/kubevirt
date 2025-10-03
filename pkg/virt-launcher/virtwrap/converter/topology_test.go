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
