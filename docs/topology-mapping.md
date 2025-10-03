# Topology Mapping in KubeVirt

## Overview

Topology mapping in KubeVirt enables virtual machines to see accurate hardware topology information that matches the physical host. This helps topology-sensitive workloads make better decisions about resource allocation and communication patterns.

## Current Status

This is the second implementation of topology mapping in KubeVirt. It provides:

- **API Support**: New `DomainSpec.Topology.Mapping.Enabled` field for enabling topology mapping
- **CPU Topology Mapping**: Maps physical CPU topology (sockets, cores, threads) to virtual topology
- **NUMA Topology Mapping**: Maps physical NUMA topology (cells, CPUs, memory) to virtual topology
- **Discovery Infrastructure**: Basic topology discovery with caching and thread safety
- **Stub Implementations**: Placeholder implementations for PCIe, memory, network, and storage topology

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
