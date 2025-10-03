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

const (
	// LogLevelVerbose is the log level for verbose messages
	LogLevelVerbose = 4
)

// ShouldMapTopology determines if topology mapping should be enabled for a VMI
// This function extends the original TopologyDiscovery with API support
func ShouldMapTopology(vmi *v1.VirtualMachineInstance) bool {
	// Check if topology mapping is explicitly enabled
	if vmi.Spec.Domain.Topology != nil &&
		vmi.Spec.Domain.Topology.Mapping != nil &&
		vmi.Spec.Domain.Topology.Mapping.Enabled {
		log.Log.Info("Topology mapping is enabled for VMI")
		return true
	}

	log.Log.V(LogLevelVerbose).Info("Topology mapping is disabled for VMI")
	return false
}
