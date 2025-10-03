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

// DiscoverNetworkTopology discovers the network topology of the host
func (td *TopologyDiscovery) DiscoverNetworkTopology() (*NetworkTopology, error) {
	log.Log.Info("Discovering network topology")

	// For now, return a simple default topology
	// This will be implemented in a later PR
	networkTopology := &NetworkTopology{
		Interfaces: []NetworkInterface{
			{
				Name:   "eth0",
				NUMA:   0,
				Speed:  1000000000, // 1 Gbps
				Driver: "virtio",
			},
		},
		Switches: []NetworkSwitch{},
	}

	td.networkTopology = networkTopology
	log.Log.Info("Discovered network topology: 1 interface")

	return networkTopology, nil
}
