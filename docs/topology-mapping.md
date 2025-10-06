# Topology Mapping in KubeVirt

## Overview

Topology mapping in KubeVirt enables virtual machines to see accurate hardware topology information that matches the physical host. This helps topology-sensitive workloads make better decisions about resource allocation and communication patterns.

## Current Status

This is the implementation of topology mapping in KubeVirt. It provides:

- **API Support**: New `DomainSpec.Topology.Mapping.Enabled` field for enabling topology mapping
- **CPU Topology Mapping**: Maps physical CPU topology (sockets, cores, threads) to virtual topology
- **NUMA Topology Mapping**: Maps physical NUMA topology (cells, CPUs, memory) to virtual topology
- **PCIe Topology Mapping**: Maps physical PCIe topology (root complexes, switches, bridges) to virtual topology
- **Cache Topology Mapping**: Maps physical cache topology (L1, L2, L3 cache levels) to virtual topology
- **Memory Topology Mapping**: Maps physical memory topology (controllers, channels, ranks) to virtual topology
- **Discovery Infrastructure**: Basic topology discovery with caching and thread safety
- **Stub Implementations**: Placeholder implementations for network and storage topology

## Architecture

The topology discovery is implemented in the `pkg/virt-handler/topology/` package:

- `types.go` - Type definitions for all topology dimensions
- `discovery.go` - Main discovery orchestrator
- `cpu.go` - CPU topology discovery
- `numa.go` - NUMA topology discovery
- `pcie.go` - PCIe topology discovery
- `cache.go` - Cache topology discovery
- `memory.go` - Memory topology discovery
- `network.go` - Network topology discovery (stub)
- `storage.go` - Storage topology discovery (stub)

## Usage

### API Configuration

Enable topology mapping in your VMI specification:

```yaml
apiVersion: kubevirt.io/v1
kind: VirtualMachineInstance
spec:
  domain:
    topology:
      mapping:
        enabled: true  # Enable automatic topology mapping
    cpu:
      cores: 4
    memory:
      guest: 4Gi
```

### Programmatic Usage

```go
// Create a new topology discovery instance
td := topology.NewTopologyDiscovery()

// Discover complete host topology
hostTopology, err := td.DiscoverHostTopology()
if err != nil {
    // Handle error
}

// Check if topology mapping should be enabled for a VMI
if topology.ShouldMapTopology(vmi) {
    // Map topology using the converter
    err := converter.MapTopology(vmi, domain, hostTopology)
    if err != nil {
        // Handle error
    }
}

// Access specific topology dimensions
cpuTopology := td.GetCPUTopology()
numaTopology := td.GetNUMATopology()
pcieTopology := td.GetPCIeTopology()
```

## PCIe Topology Mapping

PCIe topology mapping creates virtual PCIe controllers that reflect the physical host's PCIe hierarchy, including root complexes, switches, and bridges.

### Features

- **Root Complex Mapping**: Maps physical PCIe root complexes to virtual root complexes
- **Switch Mapping**: Maps physical PCIe switches to virtual switches  
- **Bridge Mapping**: Maps physical PCIe bridges to virtual bridges
- **Bandwidth Awareness**: Preserves PCIe bandwidth characteristics
- **NUMA Affinity**: Maintains PCIe device NUMA node associations

### PCIe Controller Types

The following libvirt PCIe controller models are supported:

- `pcie-root`: Root PCIe complex
- `pcie-switch-upstream-port`: PCIe switch upstream port
- `pcie-to-pci-bridge`: PCIe to PCI bridge

## Cache Topology Mapping

Cache topology mapping creates virtual cache configurations that reflect the physical host's CPU cache hierarchy, including L1, L2, and L3 cache levels.

### Features

- **Cache Level Mapping**: Maps physical cache levels (L1, L2, L3) to virtual cache levels
- **Cache Type Support**: Supports unified, data, and instruction cache types
- **Cache Policy Mapping**: Maps cache policies (write-back, write-through, write-around)
- **Associativity Mapping**: Maps cache associativity (direct, associative, fully-associative)
- **NUMA Affinity**: Maintains cache NUMA node associations
- **Cache Sharing**: Tracks which CPUs share each cache level

### Cache Configuration

The following cache configurations are supported:

- **Level**: Cache level (1, 2, 3, etc.)
- **Type**: Cache type (unified, data, instruction)
- **Size**: Cache size in bytes
- **Line Size**: Cache line size in bytes
- **Associativity**: Cache associativity configuration
- **Policy**: Cache write policy
- **Mode**: Libvirt cache mode (passthrough, emulate, disable)

### Cache Discovery

Cache topology is discovered by examining `/sys/devices/system/cpu/cpu*/cache/index*` directories, which contain:

- `level`: Cache level
- `type`: Cache type
- `size`: Cache size
- `coherency_line_size`: Cache line size
- `ways_of_associativity`: Cache associativity
- `write_policy`: Cache write policy

## Memory Topology Mapping

Memory topology mapping creates virtual memory controllers that reflect the physical host's memory hierarchy, including controllers, channels, and ranks.

### Features

- **Memory Controller Mapping**: Maps physical memory controllers to virtual controllers
- **Channel Mapping**: Maps physical memory channels to virtual channels
- **Rank Mapping**: Maps physical memory ranks to virtual ranks
- **NUMA Integration**: Integrates with NUMA topology for optimal memory placement
- **Memory Backing Configuration**: Configures memory allocation modes based on topology

### Memory Topology Components

The memory topology includes:

- **Controllers**: Memory controllers per NUMA node
- **Channels**: Memory channels per controller
- **Ranks**: Memory ranks per channel with size information

### Memory Allocation

Memory topology mapping configures:

- **Memory Backing**: Sets up memory backing configuration
- **Allocation Mode**: Configures immediate memory allocation
- **NUMA Affinity**: Maintains memory controller NUMA associations

### Memory Discovery

Memory topology is discovered by examining `/sys/devices/system/node/node*/meminfo` files, which contain:

- `MemTotal`: Total memory in the NUMA node
- `MemFree`: Free memory in the NUMA node
- `MemAvailable`: Available memory in the NUMA node

The discovery uses heuristics to estimate memory channels and ranks based on total memory size.

## Future Work

This infrastructure will be extended in subsequent PRs to:

1. Add comprehensive topology mapping API
2. Implement actual topology mapping logic
3. Add support for all topology dimensions
4. Integrate with libvirt XML generation
5. Add feature gates for gradual rollout

## Testing

The topology discovery includes basic unit tests. Integration tests will be added in later PRs using nested virtualization with known topology configurations.
