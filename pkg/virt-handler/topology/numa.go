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
	"kubevirt.io/client-go/log"
)

// DiscoverNUMATopology discovers the NUMA topology of the host
func (td *TopologyDiscovery) DiscoverNUMATopology() (*NUMATopology, error) {
	log.Log.Info("Discovering NUMA topology")

	// For now, return a simple default topology
	// This will be implemented in a later PR when we integrate with libvirt capabilities
	numaTopology := &NUMATopology{
		Cells: []NUMACell{
			{
				ID:     0,
				CPUs:   []uint32{0},
				Memory: 0, // Will be filled by memory discovery
			},
		},
	}

	td.numaTopology = numaTopology
	log.Log.Infof("Discovered NUMA topology: %d cells", len(numaTopology.Cells))

	return numaTopology, nil
}
