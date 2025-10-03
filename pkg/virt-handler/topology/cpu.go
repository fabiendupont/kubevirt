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

// DiscoverCPUTopology discovers the CPU topology of the host
func (td *TopologyDiscovery) DiscoverCPUTopology() (*CPUTopology, error) {
	log.Log.Info("Discovering CPU topology")

	// For now, return a simple default topology
	// This will be implemented in a later PR when we integrate with libvirt capabilities
	cpuTopology := &CPUTopology{
		Sockets:  1,
		Dies:     1,
		Clusters: 1,
		Cores:    1,
		Threads:  1,
	}

	td.cpuTopology = cpuTopology
	log.Log.Infof("Discovered CPU topology: sockets=%d, dies=%d, clusters=%d, cores=%d, threads=%d",
		cpuTopology.Sockets, cpuTopology.Dies, cpuTopology.Clusters, cpuTopology.Cores, cpuTopology.Threads)

	return cpuTopology, nil
}
