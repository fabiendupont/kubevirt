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
	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/log"
)

// ShouldMapTopology determines if topology mapping should be enabled for a VMI
func ShouldMapTopology(vmi *v1.VirtualMachineInstance) bool {
	if vmi.Spec.Domain.Topology == nil {
		return false
	}

	if vmi.Spec.Domain.Topology.Mapping == nil {
		return false
	}

	return vmi.Spec.Domain.Topology.Mapping.Enabled
}

// MapTopology maps physical topology to virtual topology for a VMI
func MapTopology(vmi *v1.VirtualMachineInstance, hostTopology *HostTopology) error {
	log.Log.Info("Mapping topology for VMI")

	// Check if topology mapping is enabled
	if !ShouldMapTopology(vmi) {
		log.Log.Info("Topology mapping is disabled, skipping")
		return nil
	}

	// Map PCIe topology
	if err := MapPCIeTopology(vmi, hostTopology); err != nil {
		return err
	}

	log.Log.Info("Topology mapping completed successfully")
	return nil
}

// MapPCIeTopology maps physical PCIe topology to virtual PCIe topology
func MapPCIeTopology(vmi *v1.VirtualMachineInstance, hostTopology *HostTopology) error {
	log.Log.Info("Mapping PCIe topology")

	if hostTopology.PCIe == nil {
		log.Log.Warning("Host PCIe topology not available, skipping PCIe mapping")
		return nil
	}

	// For Phase 1, we'll focus on discovering and logging the PCIe topology
	// The actual libvirt XML generation will be implemented in the converter
	log.Log.Infof("Mapped PCIe topology: %d root complexes, %d switches, %d bridges, %d devices",
		len(hostTopology.PCIe.RootComplexes),
		len(hostTopology.PCIe.Switches),
		len(hostTopology.PCIe.Bridges),
		len(hostTopology.PCIe.Devices))

	// Log details about root complexes
	for _, rootComplex := range hostTopology.PCIe.RootComplexes {
		log.Log.Infof("Root complex %d (NUMA: %d): %d devices",
			rootComplex.ID, rootComplex.NUMA, len(rootComplex.Devices))
	}

	// Log details about devices
	for _, device := range hostTopology.PCIe.Devices {
		log.Log.Infof("Device %s: vendor=%s, device=%s, class=%s, NUMA=%d, bandwidth=%d MB/s",
			device.Address, device.VendorID, device.DeviceID, device.Class, device.NUMA, device.Bandwidth)
	}

	return nil
}
