# Topology Mapping in KubeVirt

## Overview

Topology mapping in KubeVirt enables virtual machines to see accurate hardware topology information that matches the physical host. This helps topology-sensitive workloads make better decisions about resource allocation and communication patterns.

## Current Status

This is the first implementation of topology discovery infrastructure. It provides:

- Basic CPU topology discovery using libvirt capabilities
- Basic NUMA topology discovery using libvirt capabilities  
- Stub implementations for PCIe, memory, network, and storage topology
- Simple caching mechanism for discovered topology

## Architecture

The topology discovery is implemented in the `pkg/virt-handler/topology/` package:

- `types.go` - Type definitions for all topology dimensions
- `discovery.go` - Main discovery orchestrator
- `cpu.go` - CPU topology discovery
- `numa.go` - NUMA topology discovery
- `pcie.go` - PCIe topology discovery (stub)
- `memory.go` - Memory topology discovery (stub)
- `network.go` - Network topology discovery (stub)
- `storage.go` - Storage topology discovery (stub)

## Usage

```go
// Create a new topology discovery instance
td := topology.NewTopologyDiscovery()

// Discover complete host topology
hostTopology, err := td.DiscoverHostTopology()
if err != nil {
    // Handle error
}

// Access specific topology dimensions
cpuTopology := td.GetCPUTopology()
numaTopology := td.GetNUMATopology()
```

## Future Work

This infrastructure will be extended in subsequent PRs to:

1. Add comprehensive topology mapping API
2. Implement actual topology mapping logic
3. Add support for all topology dimensions
4. Integrate with libvirt XML generation
5. Add feature gates for gradual rollout

## Testing

The topology discovery includes basic unit tests. Integration tests will be added in later PRs using nested virtualization with known topology configurations.
