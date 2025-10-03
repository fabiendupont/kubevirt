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

// DiscoverMemoryTopology discovers the memory topology of the host
func (td *TopologyDiscovery) DiscoverMemoryTopology() (*MemoryTopology, error) {
	log.Log.Info("Discovering memory topology")

	// For now, return a simple default topology
	// This will be implemented in a later PR
	memoryTopology := &MemoryTopology{
		Controllers: []MemoryController{
			{
				ID:       0,
				NUMA:     0,
				Channels: []uint32{0},
			},
		},
		Channels: []MemoryChannel{
			{
				ID:         0,
				Controller: 0,
				Ranks:      []uint32{0},
			},
		},
		Ranks: []MemoryRank{
			{
				ID:      0,
				Channel: 0,
				Size:    0, // Will be filled by actual memory discovery
			},
		},
	}

	td.memoryTopology = memoryTopology
	log.Log.Info("Discovered memory topology: 1 controller, 1 channel, 1 rank")

	return memoryTopology, nil
}
