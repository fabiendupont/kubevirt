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
	PCIe *PCIeTopology `json:"pcie,omitempty"`
}

// PCIeTopology represents the PCIe topology of the host
type PCIeTopology struct {
	RootComplexes []PCIeRootComplex `json:"rootComplexes"`
	Switches      []PCIeSwitch      `json:"switches"`
	Bridges       []PCIeBridge      `json:"bridges"`
	Expanders     []PCIeExpander    `json:"expanders"`
	Devices       []PCIeDevice      `json:"devices"`
}

// PCIeRootComplex represents a PCIe root complex
type PCIeRootComplex struct {
	ID      uint32       `json:"id"`
	NUMA    uint32       `json:"numa"`
	Devices []PCIeDevice `json:"devices"`
}

// PCIeSwitch represents a PCIe switch
type PCIeSwitch struct {
	ID      uint32       `json:"id"`
	NUMA    uint32       `json:"numa"`
	Devices []PCIeDevice `json:"devices"`
}

// PCIeBridge represents a PCIe bridge
type PCIeBridge struct {
	ID      uint32       `json:"id"`
	NUMA    uint32       `json:"numa"`
	Devices []PCIeDevice `json:"devices"`
}

// PCIeExpander represents a PCIe expander bus
type PCIeExpander struct {
	ID      uint32       `json:"id"`
	NUMA    uint32       `json:"numa"`
	Devices []PCIeDevice `json:"devices"`
}

// PCIeDevice represents a PCIe device
type PCIeDevice struct {
	Address   string `json:"address"` // e.g., "0000:01:00.0"
	VendorID  string `json:"vendorId"`
	DeviceID  string `json:"deviceId"`
	Class     string `json:"class"`
	NUMA      uint32 `json:"numa"`
	Bandwidth uint64 `json:"bandwidth"` // Estimated bandwidth in MB/s
}
