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
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"kubevirt.io/client-go/log"
)

const (
	cpuBasePath = "/sys/devices/system/cpu"
)

// DiscoverCacheTopology discovers the cache topology of the host
func (td *TopologyDiscovery) DiscoverCacheTopology() (*CacheTopology, error) {
	log.Log.Info("Discovering cache topology")

	cacheTopology := &CacheTopology{
		Levels: []CacheLevel{},
	}

	// Discover cache levels by examining CPU cache directories
	cacheLevels := make(map[uint32]*CacheLevel)

	err := filepath.Walk(cpuBasePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors, continue walking
		}

		// Look for cache directories (e.g., cpu0/cache/index0, cpu0/cache/index1, etc.)
		if strings.Contains(path, "/cache/index") {
			cacheInfo, err := parseCacheDirectory(path)
			if err != nil {
				log.Log.V(4).Infof("Failed to parse cache directory %s: %v", path, err)
				return nil
			}

			// Group caches by level
			if cacheLevels[cacheInfo.Level] == nil {
				cacheLevels[cacheInfo.Level] = &CacheLevel{
					Level:         cacheInfo.Level,
					Type:          cacheInfo.Type,
					Size:          cacheInfo.Size,
					LineSize:      cacheInfo.LineSize,
					Associativity: cacheInfo.Associativity,
					Policy:        cacheInfo.Policy,
					SharedBy:      []uint32{},
					Caches:        []CacheInfo{},
				}
			}

			// Add this cache instance to the level
			cacheLevels[cacheInfo.Level].Caches = append(cacheLevels[cacheInfo.Level].Caches, *cacheInfo)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to discover cache topology: %w", err)
	}

	// Convert map to slice and determine shared CPUs
	for level, cacheLevel := range cacheLevels {
		// Determine which CPUs share this cache level
		sharedCPUs := determineSharedCPUs(level, cacheLevel.Caches)
		cacheLevel.SharedBy = sharedCPUs

		// Determine NUMA node for this cache level
		cacheLevel.NUMA = determineCacheNUMANode(cacheLevel.Caches)

		cacheTopology.Levels = append(cacheTopology.Levels, *cacheLevel)
		log.Log.Infof("Discovered cache level %d: type=%s, size=%d bytes, line=%d bytes, shared by %d CPUs",
			cacheLevel.Level, cacheLevel.Type, cacheLevel.Size, cacheLevel.LineSize, len(sharedCPUs))
	}

	td.cacheTopology = cacheTopology
	log.Log.Infof("Discovered cache topology: %d levels", len(cacheTopology.Levels))

	return cacheTopology, nil
}

// parseCacheDirectory parses cache information from a sysfs cache directory
func parseCacheDirectory(cachePath string) (*CacheInfo, error) {
	cacheInfo := &CacheInfo{}

	// Extract CPU ID and cache index from path
	// Path format: /sys/devices/system/cpu/cpu0/cache/index0
	pathParts := strings.Split(cachePath, "/")
	if len(pathParts) < 6 {
		return nil, fmt.Errorf("invalid cache path format: %s", cachePath)
	}

	// Parse CPU ID
	cpuPart := pathParts[5] // cpu0
	if !strings.HasPrefix(cpuPart, "cpu") {
		return nil, fmt.Errorf("invalid CPU path: %s", cpuPart)
	}
	cpuIDStr := strings.TrimPrefix(cpuPart, "cpu")
	cpuID, err := strconv.ParseUint(cpuIDStr, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid CPU ID: %s", cpuIDStr)
	}

	// Parse cache index
	cachePart := pathParts[7] // index0
	if !strings.HasPrefix(cachePart, "index") {
		return nil, fmt.Errorf("invalid cache index path: %s", cachePart)
	}
	cacheIDStr := strings.TrimPrefix(cachePart, "index")
	cacheID, err := strconv.ParseUint(cacheIDStr, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid cache ID: %s", cacheIDStr)
	}

	cacheInfo.ID = uint32(cacheID)

	// Read cache level
	levelPath := filepath.Join(cachePath, "level")
	if levelData, err := os.ReadFile(levelPath); err == nil {
		if level, err := strconv.ParseUint(strings.TrimSpace(string(levelData)), 10, 32); err == nil {
			cacheInfo.Level = uint32(level)
		}
	}

	// Read cache type
	typePath := filepath.Join(cachePath, "type")
	if typeData, err := os.ReadFile(typePath); err == nil {
		cacheInfo.Type = strings.TrimSpace(string(typeData))
	}

	// Read cache size
	sizePath := filepath.Join(cachePath, "size")
	if sizeData, err := os.ReadFile(sizePath); err == nil {
		sizeStr := strings.TrimSpace(string(sizeData))
		// Parse size (e.g., "32K", "1M")
		if size, err := parseCacheSize(sizeStr); err == nil {
			cacheInfo.Size = size
		}
	}

	// Read cache line size
	lineSizePath := filepath.Join(cachePath, "coherency_line_size")
	if lineSizeData, err := os.ReadFile(lineSizePath); err == nil {
		if lineSize, err := strconv.ParseUint(strings.TrimSpace(string(lineSizeData)), 10, 32); err == nil {
			cacheInfo.LineSize = uint32(lineSize)
		}
	}

	// Read cache associativity
	assocPath := filepath.Join(cachePath, "ways_of_associativity")
	if assocData, err := os.ReadFile(assocPath); err == nil {
		assocStr := strings.TrimSpace(string(assocData))
		cacheInfo.Associativity = parseAssociativity(assocStr)
	}

	// Read cache policy
	policyPath := filepath.Join(cachePath, "write_policy")
	if policyData, err := os.ReadFile(policyPath); err == nil {
		cacheInfo.Policy = strings.TrimSpace(string(policyData))
	}

	// Set NUMA node (simplified - assume same as CPU)
	cacheInfo.NUMA = uint32(cpuID)

	return cacheInfo, nil
}

// parseCacheSize parses cache size strings like "32K", "1M", "2G"
func parseCacheSize(sizeStr string) (uint64, error) {
	sizeStr = strings.TrimSpace(sizeStr)
	if sizeStr == "" {
		return 0, fmt.Errorf("empty size string")
	}

	// Extract number and unit
	var numStr, unitStr string
	for i, char := range sizeStr {
		if char >= '0' && char <= '9' {
			numStr += string(char)
		} else {
			unitStr = sizeStr[i:]
			break
		}
	}

	if numStr == "" {
		return 0, fmt.Errorf("no number found in size string: %s", sizeStr)
	}

	num, err := strconv.ParseUint(numStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number in size string: %s", numStr)
	}

	// Convert unit to bytes
	switch strings.ToUpper(unitStr) {
	case "K", "KB":
		return num * 1024, nil
	case "M", "MB":
		return num * 1024 * 1024, nil
	case "G", "GB":
		return num * 1024 * 1024 * 1024, nil
	case "":
		return num, nil // Assume bytes if no unit
	default:
		return 0, fmt.Errorf("unknown unit: %s", unitStr)
	}
}

// parseAssociativity converts numeric associativity to descriptive string
func parseAssociativity(assocStr string) string {
	assocStr = strings.TrimSpace(assocStr)
	if assocStr == "" {
		return "unknown"
	}

	assoc, err := strconv.ParseUint(assocStr, 10, 32)
	if err != nil {
		return "unknown"
	}

	switch assoc {
	case 0:
		return "fully-associative"
	case 1:
		return "direct"
	default:
		return fmt.Sprintf("%d-way associative", assoc)
	}
}

// determineSharedCPUs determines which CPUs share a cache level
func determineSharedCPUs(level uint32, caches []CacheInfo) []uint32 {
	// For now, return a simple implementation
	// In a real implementation, this would analyze the cache sharing information
	sharedCPUs := make([]uint32, 0)
	for _, cache := range caches {
		// Extract CPU ID from cache path (simplified)
		// In reality, we'd need to track which CPU each cache belongs to
		sharedCPUs = append(sharedCPUs, cache.NUMA) // Using NUMA as proxy for CPU ID
	}
	return sharedCPUs
}

// determineCacheNUMANode determines the NUMA node for a cache level
func determineCacheNUMANode(caches []CacheInfo) uint32 {
	if len(caches) == 0 {
		return 0
	}
	// Return the NUMA node of the first cache (simplified)
	return caches[0].NUMA
}
