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
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"kubevirt.io/client-go/log"
)

const (
	memInfoPath  = "/proc/meminfo"
	numaBasePath = "/sys/devices/system/node"
)

// DiscoverMemoryTopology discovers the memory topology of the host
func (td *TopologyDiscovery) DiscoverMemoryTopology() (*MemoryTopology, error) {
	log.Log.Info("Discovering memory topology")

	memoryTopology := &MemoryTopology{
		Controllers: []MemoryController{},
		Channels:    []MemoryChannel{},
		Ranks:       []MemoryRank{},
	}

	// Discover memory controllers from NUMA nodes
	err := filepath.Walk(numaBasePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors, continue walking
		}

		// Look for NUMA node directories (e.g., node0, node1, etc.)
		if strings.HasPrefix(info.Name(), "node") && info.IsDir() {
			nodeIDStr := strings.TrimPrefix(info.Name(), "node")
			nodeID, err := strconv.ParseUint(nodeIDStr, 10, 32)
			if err != nil {
				log.Log.V(4).Infof("Invalid NUMA node ID: %s", nodeIDStr)
				return nil
			}

			// Discover memory controller for this NUMA node
			controller, channels, ranks, err := discoverMemoryController(uint32(nodeID), path)
			if err != nil {
				log.Log.V(4).Infof("Failed to discover memory controller for node %d: %v", nodeID, err)
				return nil
			}

			if controller != nil {
				memoryTopology.Controllers = append(memoryTopology.Controllers, *controller)
				memoryTopology.Channels = append(memoryTopology.Channels, channels...)
				memoryTopology.Ranks = append(memoryTopology.Ranks, ranks...)
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to discover memory topology: %w", err)
	}

	// If no controllers were discovered, create a default one
	if len(memoryTopology.Controllers) == 0 {
		memoryTopology = createDefaultMemoryTopology()
	}

	td.memoryTopology = memoryTopology
	log.Log.Infof("Discovered memory topology: %d controllers, %d channels, %d ranks",
		len(memoryTopology.Controllers), len(memoryTopology.Channels), len(memoryTopology.Ranks))

	return memoryTopology, nil
}

// discoverMemoryController discovers memory controller information for a NUMA node
func discoverMemoryController(nodeID uint32, nodePath string) (*MemoryController, []MemoryChannel, []MemoryRank, error) {
	// Read memory information from the NUMA node
	meminfoPath := filepath.Join(nodePath, "meminfo")
	memInfo, err := parseMemInfo(meminfoPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to parse meminfo for node %d: %w", nodeID, err)
	}

	// Create memory controller
	controller := &MemoryController{
		ID:       nodeID,
		NUMA:     nodeID,
		Channels: []uint32{},
	}

	// Discover memory channels and ranks
	channels, ranks, err := discoverMemoryChannelsAndRanks(nodeID, memInfo)
	if err != nil {
		log.Log.V(4).Infof("Failed to discover channels and ranks for node %d: %v", nodeID, err)
		// Create default channels and ranks
		channels, ranks = createDefaultChannelsAndRanks(nodeID, memInfo)
	}

	// Update controller with discovered channels
	for _, channel := range channels {
		controller.Channels = append(controller.Channels, channel.ID)
	}

	return controller, channels, ranks, nil
}

// parseMemInfo parses memory information from a meminfo file
func parseMemInfo(meminfoPath string) (map[string]uint64, error) {
	file, err := os.Open(meminfoPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	memInfo := make(map[string]uint64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			key := strings.TrimSuffix(parts[0], ":")
			if value, err := strconv.ParseUint(parts[1], 10, 64); err == nil {
				memInfo[key] = value
			}
		}
	}

	return memInfo, scanner.Err()
}

// discoverMemoryChannelsAndRanks discovers memory channels and ranks for a NUMA node
func discoverMemoryChannelsAndRanks(nodeID uint32, memInfo map[string]uint64) ([]MemoryChannel, []MemoryRank, error) {
	channels := []MemoryChannel{}
	ranks := []MemoryRank{}

	// Try to discover memory channels from sysfs
	// This is a simplified implementation - real implementation would read from
	// memory controller specific sysfs entries
	totalMem := memInfo["MemTotal"] // in KB
	if totalMem == 0 {
		return channels, ranks, fmt.Errorf("no memory found for node %d", nodeID)
	}

	// Estimate memory channels based on total memory
	// This is a heuristic - real implementation would read actual hardware info
	numChannels := estimateMemoryChannels(totalMem)
	channelSize := totalMem / uint64(numChannels)

	for i := uint32(0); i < numChannels; i++ {
		channel := MemoryChannel{
			ID:         i,
			Controller: nodeID,
			Ranks:      []uint32{},
		}

		// Estimate ranks per channel
		numRanks := estimateMemoryRanks(channelSize)
		for j := uint32(0); j < numRanks; j++ {
			rank := MemoryRank{
				ID:      j,
				Channel: i,
				Size:    channelSize / uint64(numRanks) * 1024, // Convert KB to bytes
			}
			ranks = append(ranks, rank)
			channel.Ranks = append(channel.Ranks, j)
		}

		channels = append(channels, channel)
	}

	return channels, ranks, nil
}

// estimateMemoryChannels estimates the number of memory channels based on total memory
func estimateMemoryChannels(totalMemKB uint64) uint32 {
	// Heuristic: assume 1 channel per 8GB of memory, minimum 1, maximum 8
	channels := totalMemKB / (8 * 1024 * 1024) // 8GB in KB
	if channels < 1 {
		channels = 1
	}
	if channels > 8 {
		channels = 8
	}
	return uint32(channels)
}

// estimateMemoryRanks estimates the number of memory ranks per channel
func estimateMemoryRanks(channelSizeKB uint64) uint32 {
	// Heuristic: assume 1 rank per 4GB of channel memory, minimum 1, maximum 4
	ranks := channelSizeKB / (4 * 1024 * 1024) // 4GB in KB
	if ranks < 1 {
		ranks = 1
	}
	if ranks > 4 {
		ranks = 4
	}
	return uint32(ranks)
}

// createDefaultChannelsAndRanks creates default memory channels and ranks
func createDefaultChannelsAndRanks(nodeID uint32, memInfo map[string]uint64) ([]MemoryChannel, []MemoryRank) {
	channels := []MemoryChannel{}
	ranks := []MemoryRank{}

	totalMem := memInfo["MemTotal"]
	if totalMem == 0 {
		totalMem = 8 * 1024 * 1024 // Default to 8GB
	}

	// Create a single channel with a single rank
	channel := MemoryChannel{
		ID:         0,
		Controller: nodeID,
		Ranks:      []uint32{0},
	}
	channels = append(channels, channel)

	rank := MemoryRank{
		ID:      0,
		Channel: 0,
		Size:    totalMem * 1024, // Convert KB to bytes
	}
	ranks = append(ranks, rank)

	return channels, ranks
}

// createDefaultMemoryTopology creates a default memory topology
func createDefaultMemoryTopology() *MemoryTopology {
	return &MemoryTopology{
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
				Size:    8 * 1024 * 1024 * 1024, // Default to 8GB
			},
		},
	}
}
