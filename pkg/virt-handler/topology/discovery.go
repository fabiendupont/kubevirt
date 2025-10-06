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
	"sync"

	"kubevirt.io/client-go/log"
)

// TopologyDiscovery handles discovery of host topology information
type TopologyDiscovery struct {
	cpuTopology     *CPUTopology
	numaTopology    *NUMATopology
	pcieTopology    *PCIeTopology
	cacheTopology   *CacheTopology
	memoryTopology  *MemoryTopology
	networkTopology *NetworkTopology
	storageTopology *StorageTopology
	iothreadTopology *IOThreadTopology

	// Cache for discovered topology
	cachedTopology *HostTopology
	discoveryMutex sync.RWMutex
}

// NewTopologyDiscovery creates a new topology discovery instance
func NewTopologyDiscovery() *TopologyDiscovery {
	return &TopologyDiscovery{}
}

// DiscoverHostTopology discovers the complete host topology
func (td *TopologyDiscovery) DiscoverHostTopology() (*HostTopology, error) {
	td.discoveryMutex.Lock()
	defer td.discoveryMutex.Unlock()

	// Return cached topology if available
	if td.cachedTopology != nil {
		return td.cachedTopology, nil
	}

	log.Log.Info("Starting host topology discovery")

	// Discover CPU topology
	cpuTopology, err := td.DiscoverCPUTopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover CPU topology")
		return nil, fmt.Errorf("failed to discover CPU topology: %v", err)
	}

	// Discover NUMA topology
	numaTopology, err := td.DiscoverNUMATopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover NUMA topology")
		return nil, fmt.Errorf("failed to discover NUMA topology: %v", err)
	}

	// Discover PCIe topology
	pcieTopology, err := td.DiscoverPCIeTopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover PCIe topology")
		return nil, fmt.Errorf("failed to discover PCIe topology: %v", err)
	}

	// Discover cache topology
	cacheTopology, err := td.DiscoverCacheTopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover cache topology")
		return nil, fmt.Errorf("failed to discover cache topology: %v", err)
	}

	// Discover memory topology
	memoryTopology, err := td.DiscoverMemoryTopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover memory topology")
		return nil, fmt.Errorf("failed to discover memory topology: %v", err)
	}

	// Discover network topology
	networkTopology, err := td.DiscoverNetworkTopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover network topology")
		return nil, fmt.Errorf("failed to discover network topology: %v", err)
	}

	// Discover storage topology
	storageTopology, err := td.DiscoverStorageTopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover storage topology")
		return nil, fmt.Errorf("failed to discover storage topology: %v", err)
	}

	// Discover I/O Thread topology
	iothreadTopology, err := td.DiscoverIOThreadTopology()
	if err != nil {
		log.Log.Reason(err).Error("Failed to discover I/O Thread topology")
		return nil, fmt.Errorf("failed to discover I/O Thread topology: %v", err)
	}

	// Create complete host topology
	hostTopology := &HostTopology{
		CPU:     cpuTopology,
		NUMA:    numaTopology,
		PCIe:    pcieTopology,
		Cache:   cacheTopology,
		Memory:  memoryTopology,
		Network: networkTopology,
		Storage: storageTopology,
		IOThread: iothreadTopology,
	}

	// Cache the discovered topology
	td.cachedTopology = hostTopology

	log.Log.Info("Host topology discovery completed successfully")
	return hostTopology, nil
}

// ShouldMapTopology determines if topology mapping should be enabled
// This will be implemented in a later PR when the API is added
func (td *TopologyDiscovery) ShouldMapTopology() bool {
	// For now, always return false
	// This will be implemented when the topology API is added
	return false
}

// GetCPUTopology returns the discovered CPU topology
func (td *TopologyDiscovery) GetCPUTopology() *CPUTopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.cpuTopology
}

// GetNUMATopology returns the discovered NUMA topology
func (td *TopologyDiscovery) GetNUMATopology() *NUMATopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.numaTopology
}

// GetPCIeTopology returns the discovered PCIe topology
func (td *TopologyDiscovery) GetPCIeTopology() *PCIeTopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.pcieTopology
}

// GetCacheTopology returns the discovered cache topology
func (td *TopologyDiscovery) GetCacheTopology() *CacheTopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.cacheTopology
}

// GetMemoryTopology returns the discovered memory topology
func (td *TopologyDiscovery) GetMemoryTopology() *MemoryTopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.memoryTopology
}

// GetNetworkTopology returns the discovered network topology
func (td *TopologyDiscovery) GetNetworkTopology() *NetworkTopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.networkTopology
}

// GetStorageTopology returns the discovered storage topology
func (td *TopologyDiscovery) GetStorageTopology() *StorageTopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.storageTopology
}

// GetIOThreadTopology returns the discovered I/O Thread topology
func (td *TopologyDiscovery) GetIOThreadTopology() *IOThreadTopology {
	td.discoveryMutex.RLock()
	defer td.discoveryMutex.RUnlock()
	return td.iothreadTopology
}
