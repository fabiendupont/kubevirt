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
	"testing"

	v1 "kubevirt.io/api/core/v1"
)

func TestShouldMapTopologyWithAPI(t *testing.T) {
	// Test with VMI that has topology mapping disabled
	vmi := &v1.VirtualMachineInstance{}
	if ShouldMapTopology(vmi) {
		t.Error("ShouldMapTopology() should return false when topology mapping is disabled")
	}

	// Test with VMI that has topology mapping enabled
	vmi.Spec.Domain.Topology = &v1.Topology{
		Mapping: &v1.TopologyMapping{
			Enabled: true,
		},
	}
	if !ShouldMapTopology(vmi) {
		t.Error("ShouldMapTopology() should return true when topology mapping is enabled")
	}
}
