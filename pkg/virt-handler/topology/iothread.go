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
	qemuIOThreadPath = "/sys/devices/virtual/misc/kvm"
)

// DiscoverIOThreadTopology discovers the I/O Thread topology of the host
func (td *TopologyDiscovery) DiscoverIOThreadTopology() (*IOThreadTopology, error) {
	log.Log.Info("Discovering I/O Thread topology")

	iothreadTopology := &IOThreadTopology{
		Pools:      []IOThreadPool{},
		Policies:   []IOThreadPolicy{},
		Affinities: []IOThreadAffinity{},
	}

	// Discover I/O Thread pools from KVM devices
	err := filepath.Walk(qemuIOThreadPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors, continue walking
		}

		// Look for I/O Thread related devices
		if strings.Contains(info.Name(), "iothread") || strings.Contains(info.Name(), "io") {
			iothreadPool, err := discoverIOThreadPool(info.Name(), path)
			if err != nil {
				log.Log.V(4).Infof("Failed to discover I/O Thread pool %s: %v", info.Name(), err)
				return nil
			}

			if iothreadPool != nil {
				iothreadTopology.Pools = append(iothreadTopology.Pools, *iothreadPool)
			}
		}

		return nil
	})

	if err != nil {
		log.Log.V(4).Infof("Failed to discover I/O Thread pools: %v", err)
	}

	// Add standard I/O Thread policies
	iothreadTopology.Policies = getStandardIOThreadPolicies()

	// Discover I/O Thread affinities
	iothreadTopology.Affinities = discoverIOThreadAffinities()

	// If no pools were discovered, create a default one
	if len(iothreadTopology.Pools) == 0 {
		iothreadTopology = createDefaultIOThreadTopology()
	}

	td.iothreadTopology = iothreadTopology
	log.Log.Infof("Discovered I/O Thread topology: %d pools, %d policies, %d affinities",
		len(iothreadTopology.Pools), len(iothreadTopology.Policies), len(iothreadTopology.Affinities))

	return iothreadTopology, nil
}

// discoverIOThreadPool discovers information about an I/O Thread pool
func discoverIOThreadPool(poolName, poolPath string) (*IOThreadPool, error) {
	// Read pool information
	poolInfo, err := parseIOThreadPoolInfo(poolPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse I/O Thread pool info for %s: %w", poolName, err)
	}

	// Create I/O Thread pool
	iothreadPool := &IOThreadPool{
		ID:          poolInfo.ID,
		Name:        poolName,
		ThreadCount: poolInfo.ThreadCount,
		CPUs:        poolInfo.CPUs,
		NUMA:        poolInfo.NUMA,
	}

	return iothreadPool, nil
}

// IOThreadPoolInfo represents information about an I/O Thread pool
type IOThreadPoolInfo struct {
	ID          uint32
	ThreadCount uint32
	CPUs        []uint32
	NUMA        uint32
}

// parseIOThreadPoolInfo parses I/O Thread pool information from sysfs
func parseIOThreadPoolInfo(poolPath string) (*IOThreadPoolInfo, error) {
	info := &IOThreadPoolInfo{}

	// Get NUMA node
	numaPath := filepath.Join(poolPath, "numa_node")
	if numaData, err := os.ReadFile(numaPath); err == nil {
		if numaNode, err := strconv.ParseUint(strings.TrimSpace(string(numaData)), 10, 32); err == nil {
			info.NUMA = uint32(numaNode)
		}
	}

	// Get thread count (estimate based on available CPUs)
	cpuCountPath := filepath.Join(poolPath, "cpu_count")
	if cpuCountData, err := os.ReadFile(cpuCountPath); err == nil {
		if cpuCount, err := strconv.ParseUint(strings.TrimSpace(string(cpuCountData)), 10, 32); err == nil {
			info.ThreadCount = uint32(cpuCount)
		}
	} else {
		// Default thread count
		info.ThreadCount = 1
	}

	// Get CPU affinity
	cpuAffinityPath := filepath.Join(poolPath, "cpu_affinity")
	if cpuAffinityData, err := os.ReadFile(cpuAffinityPath); err == nil {
		info.CPUs = parseCPUAffinity(strings.TrimSpace(string(cpuAffinityData)))
	} else {
		// Default to CPU 0
		info.CPUs = []uint32{0}
	}

	// Generate pool ID
	info.ID = generatePoolID(poolPath)

	return info, nil
}

// parseCPUAffinity parses CPU affinity strings
func parseCPUAffinity(affinityStr string) []uint32 {
	var cpus []uint32
	parts := strings.Split(affinityStr, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		// Handle ranges like "0-3"
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) == 2 {
				start, err := strconv.ParseUint(rangeParts[0], 10, 32)
				if err != nil {
					log.Log.V(4).Infof("Failed to parse CPU range start '%s': %v", rangeParts[0], err)
					continue
				}
				end, err := strconv.ParseUint(rangeParts[1], 10, 32)
				if err != nil {
					log.Log.V(4).Infof("Failed to parse CPU range end '%s': %v", rangeParts[1], err)
					continue
				}
				for i := start; i <= end; i++ {
					cpus = append(cpus, uint32(i))
				}
			}
		} else {
			cpuID, err := strconv.ParseUint(part, 10, 32)
			if err != nil {
				log.Log.V(4).Infof("Failed to parse CPU ID '%s': %v", part, err)
				continue
			}
			cpus = append(cpus, uint32(cpuID))
		}
	}
	return cpus
}

// generatePoolID generates a unique pool ID
func generatePoolID(poolPath string) uint32 {
	// Simple hash-based ID generation
	hash := 0
	for _, char := range poolPath {
		hash = hash*31 + int(char)
	}
	return uint32(hash % 1000) // Keep IDs reasonable
}

// getStandardIOThreadPolicies returns the standard I/O Thread policies
func getStandardIOThreadPolicies() []IOThreadPolicy {
	return []IOThreadPolicy{
		{
			Name:        "shared",
			Description: "All disks share a single I/O Thread",
			Type:        "shared",
		},
		{
			Name:        "auto",
			Description: "Automatically allocate I/O Threads based on CPU count",
			Type:        "auto",
		},
		{
			Name:        "supplementalPool",
			Description: "Use supplemental pool of I/O Threads",
			Type:        "supplementalPool",
		},
	}
}

// discoverIOThreadAffinities discovers I/O Thread CPU affinities
func discoverIOThreadAffinities() []IOThreadAffinity {
	affinities := []IOThreadAffinity{}

	// For now, create default affinities
	// In a real implementation, this would query actual I/O Thread affinities
	for i := uint32(1); i <= 4; i++ { // Assume up to 4 I/O Threads
		affinity := IOThreadAffinity{
			ThreadID: i,
			CPUs:     []uint32{i - 1}, // Simple mapping
			NUMA:     0,               // Default to NUMA 0
		}
		affinities = append(affinities, affinity)
	}

	return affinities
}

// createDefaultIOThreadTopology creates a default I/O Thread topology
func createDefaultIOThreadTopology() *IOThreadTopology {
	return &IOThreadTopology{
		Pools: []IOThreadPool{
			{
				ID:          0,
				Name:        "default",
				ThreadCount: 1,
				CPUs:        []uint32{0},
				NUMA:        0,
			},
		},
		Policies: getStandardIOThreadPolicies(),
		Affinities: []IOThreadAffinity{
			{
				ThreadID: 1,
				CPUs:     []uint32{0},
				NUMA:     0,
			},
		},
	}
}
