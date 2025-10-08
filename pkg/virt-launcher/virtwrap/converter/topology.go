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

package converter

import (
	"fmt"

	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/log"

	"kubevirt.io/kubevirt/pkg/virt-handler/topology"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

// MapTopology maps physical topology to virtual topology for a VMI
func MapTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping topology for VMI")

	// Check if topology mapping is enabled
	if !topology.ShouldMapTopology(vmi) {
		log.Log.Info("Topology mapping is disabled, skipping")
		return nil
	}

	// Map PCIe topology
	if err := mapPCIeTopology(vmi, domain, hostTopology); err != nil {
		return fmt.Errorf("failed to map PCIe topology: %v", err)
	}

	log.Log.Info("Topology mapping completed successfully")
	return nil
}

// mapPCIeTopology maps physical PCIe topology to virtual PCIe topology
func mapPCIeTopology(vmi *v1.VirtualMachineInstance, domain *api.DomainSpec, hostTopology *topology.HostTopology) error {
	log.Log.Info("Mapping PCIe topology")

	if hostTopology.PCIe == nil {
		log.Log.Warning("Host PCIe topology not available, skipping PCIe mapping")
		return nil
	}

	// Create PCIe controllers based on physical topology
	controllers := []api.Controller{}

	// Add root complex controllers
	for _, rootComplex := range hostTopology.PCIe.RootComplexes {
		controller := api.Controller{
			Type:  "pci",
			Index: fmt.Sprintf("%d", rootComplex.ID),
			Model: "pcie-root",
			Address: &api.Address{
				Type:     api.AddressPCI,
				Domain:   "0x0000",
				Bus:      fmt.Sprintf("0x%02x", rootComplex.ID),
				Slot:     "0x00",
				Function: "0x0",
			},
		}
		controllers = append(controllers, controller)
	}

	// Add PCIe switch controllers
	for _, switchDevice := range hostTopology.PCIe.Switches {
		controller := api.Controller{
			Type:  "pci",
			Index: fmt.Sprintf("%d", switchDevice.ID),
			Model: "pcie-switch-upstream-port",
			Address: &api.Address{
				Type:     api.AddressPCI,
				Domain:   "0x0000",
				Bus:      fmt.Sprintf("0x%02x", switchDevice.ID),
				Slot:     "0x00",
				Function: "0x0",
			},
		}
		controllers = append(controllers, controller)
	}

	// Add PCIe bridge controllers
	for _, bridge := range hostTopology.PCIe.Bridges {
		controller := api.Controller{
			Type:  "pci",
			Index: fmt.Sprintf("%d", bridge.ID),
			Model: "pcie-to-pci-bridge",
			Address: &api.Address{
				Type:     api.AddressPCI,
				Domain:   "0x0000",
				Bus:      fmt.Sprintf("0x%02x", bridge.ID),
				Slot:     "0x00",
				Function: "0x0",
			},
		}
		controllers = append(controllers, controller)
	}

	// Add PCIe expander bus controllers (for high-density systems)
	for _, expander := range hostTopology.PCIe.Expanders {
		controller := api.Controller{
			Type:  "pci",
			Index: fmt.Sprintf("%d", expander.ID),
			Model: "pcie-expander-bus",
			Address: &api.Address{
				Type:     api.AddressPCI,
				Domain:   "0x0000",
				Bus:      fmt.Sprintf("0x%02x", expander.ID),
				Slot:     "0x00",
				Function: "0x0",
			},
		}
		controllers = append(controllers, controller)
	}

	// Apply PCIe controllers to the domain
	if domain.Devices.Controllers == nil {
		domain.Devices.Controllers = []api.Controller{}
	}
	domain.Devices.Controllers = append(domain.Devices.Controllers, controllers...)

	log.Log.Infof("Mapped PCIe topology: %d controllers", len(controllers))

	return nil
}
