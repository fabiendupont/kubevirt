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
)

func TestNewTopologyDiscovery(t *testing.T) {
	td := NewTopologyDiscovery()
	if td == nil {
		t.Fatal("NewTopologyDiscovery() returned nil")
	}
}

func TestShouldMapTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Should return false for now
	if td.ShouldMapTopology() {
		t.Error("ShouldMapTopology() should return false")
	}
}

func TestDiscoverHostTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// This will fail in unit tests since we don't have libvirt capabilities
	// But we can test that it doesn't panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("DiscoverHostTopology() panicked: %v", r)
		}
	}()

	// Test that discovery works with our stub implementation
	hostTopology, err := td.DiscoverHostTopology()
	if err != nil {
		t.Fatalf("DiscoverHostTopology() failed: %v", err)
	}

	// Verify that topology was discovered
	if hostTopology == nil {
		t.Error("Host topology should not be nil")
		return
	}
	if hostTopology.CPU == nil {
		t.Error("CPU topology should be discovered")
	}
	if hostTopology.NUMA == nil {
		t.Error("NUMA topology should be discovered")
	}
}
