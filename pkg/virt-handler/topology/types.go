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

// HostTopology represents the complete topology information of a host
type HostTopology struct {
	CPU     *CPUTopology     `json:"cpu,omitempty"`
	NUMA    *NUMATopology    `json:"numa,omitempty"`
	PCIe    *PCIeTopology    `json:"pcie,omitempty"`
	Cache   *CacheTopology   `json:"cache,omitempty"`
	Memory  *MemoryTopology  `json:"memory,omitempty"`
	Network *NetworkTopology `json:"network,omitempty"`
	Storage *StorageTopology `json:"storage,omitempty"`
	IOThread *IOThreadTopology `json:"iothread,omitempty"`
}

// CPUTopology represents the CPU topology of the host
type CPUTopology struct {
	Sockets  uint32 `json:"sockets"`
	Dies     uint32 `json:"dies"`
	Clusters uint32 `json:"clusters"`
	Cores    uint32 `json:"cores"`
	Threads  uint32 `json:"threads"`
}

// NUMATopology represents the NUMA topology of the host
type NUMATopology struct {
	Cells []NUMACell `json:"cells"`
}

// NUMACell represents a single NUMA cell
type NUMACell struct {
	ID        uint32         `json:"id"`
	CPUs      []uint32       `json:"cpus"`
	Memory    uint64         `json:"memory"`
	Distances []NUMADistance `json:"distances"`
	Caches    []NUMACache    `json:"caches"`
}

// NUMADistance represents the distance between NUMA cells
type NUMADistance struct {
	Target uint32 `json:"target"`
	Value  uint32 `json:"value"`
}

// NUMACache represents cache information for a NUMA cell
type NUMACache struct {
	Level         uint32 `json:"level"`
	Associativity string `json:"associativity"`
	Policy        string `json:"policy"`
	Size          uint64 `json:"size"`
	Line          uint32 `json:"line"`
}

// PCIeTopology represents the PCIe topology of the host
type PCIeTopology struct {
	RootComplexes []PCIeRootComplex `json:"rootComplexes"`
	Switches      []PCIeSwitch      `json:"switches"`
	Bridges       []PCIeBridge      `json:"bridges"`
}

// PCIeRootComplex represents a PCIe root complex
type PCIeRootComplex struct {
	ID      uint32   `json:"id"`
	NUMA    uint32   `json:"numa"`
	Devices []string `json:"devices"`
}

// PCIeSwitch represents a PCIe switch
type PCIeSwitch struct {
	ID      uint32   `json:"id"`
	Parent  uint32   `json:"parent"`
	NUMA    uint32   `json:"numa"`
	Devices []string `json:"devices"`
}

// PCIeBridge represents a PCIe bridge
type PCIeBridge struct {
	ID      uint32   `json:"id"`
	Parent  uint32   `json:"parent"`
	NUMA    uint32   `json:"numa"`
	Devices []string `json:"devices"`
}

// CacheTopology represents the cache topology of the host
type CacheTopology struct {
	Levels []CacheLevel `json:"levels"`
}

// CacheLevel represents a cache level (L1, L2, L3, etc.)
type CacheLevel struct {
	Level         uint32      `json:"level"`
	Type          string      `json:"type"`          // "unified", "data", "instruction"
	Size          uint64      `json:"size"`          // Size in bytes
	LineSize      uint32      `json:"lineSize"`      // Cache line size in bytes
	Associativity string      `json:"associativity"` // "direct", "associative", "fully-associative"
	Policy        string      `json:"policy"`        // "write-through", "write-back", "write-around"
	SharedBy      []uint32    `json:"sharedBy"`      // CPU IDs that share this cache
	NUMA          uint32      `json:"numa"`          // NUMA node this cache belongs to
	Caches        []CacheInfo `json:"caches"`        // Individual cache instances
}

// CacheInfo represents individual cache information
type CacheInfo struct {
	ID            uint32   `json:"id"`
	Level         uint32   `json:"level"`
	Type          string   `json:"type"`
	Size          uint64   `json:"size"`
	LineSize      uint32   `json:"lineSize"`
	Associativity string   `json:"associativity"`
	Policy        string   `json:"policy"`
	SharedBy      []uint32 `json:"sharedBy"`
	NUMA          uint32   `json:"numa"`
}

// MemoryTopology represents the memory topology of the host
type MemoryTopology struct {
	Controllers []MemoryController `json:"controllers"`
	Channels    []MemoryChannel    `json:"channels"`
	Ranks       []MemoryRank       `json:"ranks"`
}

// MemoryController represents a memory controller
type MemoryController struct {
	ID       uint32   `json:"id"`
	NUMA     uint32   `json:"numa"`
	Channels []uint32 `json:"channels"`
}

// MemoryChannel represents a memory channel
type MemoryChannel struct {
	ID         uint32   `json:"id"`
	Controller uint32   `json:"controller"`
	Ranks      []uint32 `json:"ranks"`
}

// MemoryRank represents a memory rank
type MemoryRank struct {
	ID      uint32 `json:"id"`
	Channel uint32 `json:"channel"`
	Size    uint64 `json:"size"`
}

// NetworkTopology represents the network topology of the host
type NetworkTopology struct {
	Interfaces []NetworkInterface `json:"interfaces"`
	Switches   []NetworkSwitch    `json:"switches"`
}

// NetworkInterface represents a network interface
type NetworkInterface struct {
	Name   string `json:"name"`
	NUMA   uint32 `json:"numa"`
	Speed  uint64 `json:"speed"`
	Driver string `json:"driver"`
}

// NetworkSwitch represents a network switch
type NetworkSwitch struct {
	ID    uint32   `json:"id"`
	NUMA  uint32   `json:"numa"`
	Ports []uint32 `json:"ports"`
}

// StorageTopology represents the storage topology of the host
type StorageTopology struct {
	Controllers []StorageController `json:"controllers"`
	Namespaces  []StorageNamespace  `json:"namespaces"`
}

// StorageController represents a storage controller
type StorageController struct {
	ID         uint32   `json:"id"`
	NUMA       uint32   `json:"numa"`
	Type       string   `json:"type"`
	Namespaces []uint32 `json:"namespaces"`
}

// StorageNamespace represents a storage namespace
type StorageNamespace struct {
	ID         uint32 `json:"id"`
	Controller uint32 `json:"controller"`
	Size       uint64 `json:"size"`
	Type       string `json:"type"`
}

// IOThreadTopology represents the I/O Thread topology of the host
type IOThreadTopology struct {
	Pools      []IOThreadPool `json:"pools"`
	Policies   []IOThreadPolicy `json:"policies"`
	Affinities []IOThreadAffinity `json:"affinities"`
}

// IOThreadPool represents an I/O Thread pool
type IOThreadPool struct {
	ID          uint32   `json:"id"`
	Name        string   `json:"name"`
	ThreadCount uint32   `json:"threadCount"`
	CPUs        []uint32 `json:"cpus"`
	NUMA        uint32   `json:"numa"`
}

// IOThreadPolicy represents an I/O Thread policy
type IOThreadPolicy struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"` // shared, auto, supplementalPool
}

// IOThreadAffinity represents I/O Thread CPU affinity
type IOThreadAffinity struct {
	ThreadID uint32   `json:"threadId"`
	CPUs     []uint32 `json:"cpus"`
	NUMA     uint32   `json:"numa"`
}
