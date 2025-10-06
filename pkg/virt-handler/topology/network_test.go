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
	"os"
	"testing"
)

func TestEstimateNetworkSpeed(t *testing.T) {
	tests := []struct {
		name     string
		driver   string
		expected uint64
	}{
		{"virtio_net", "virtio_net", 10000000000}, // 10 Gbps
		{"e1000", "e1000", 1000000000},            // 1 Gbps
		{"e1000e", "e1000e", 1000000000},          // 1 Gbps
		{"igb", "igb", 1000000000},                // 1 Gbps
		{"ixgbe", "ixgbe", 10000000000},           // 10 Gbps
		{"mlx5_core", "mlx5_core", 25000000000},  // 25 Gbps
		{"mlx4_core", "mlx4_core", 10000000000},  // 10 Gbps
		{"unknown", "unknown", 1000000000},        // Default 1 Gbps
		{"empty", "", 1000000000},                 // Default 1 Gbps
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := estimateNetworkSpeed(tt.driver)
			if result != tt.expected {
				t.Errorf("estimateNetworkSpeed(%s) = %d, expected %d", tt.driver, result, tt.expected)
			}
		})
	}
}

func TestParseNetworkInterfaceInfo(t *testing.T) {
	// Test with mock interface content
	interfaceContent := `1000` // Speed in Mbps

	// Create a temporary file with interface content
	tmpFile := createTempInterfaceFile(t, interfaceContent)
	defer cleanupTempInterfaceFile(t, tmpFile)

	// Create mock interface directory structure
	interfaceDir := createTempInterfaceDir(t, tmpFile)
	defer cleanupTempDir(t, interfaceDir)

	interfaceInfo, err := parseNetworkInterfaceInfo(interfaceDir)
	if err != nil {
		t.Fatalf("parseNetworkInterfaceInfo() failed: %v", err)
	}

	// Verify parsed values
	if interfaceInfo.Speed != 1000000000 { // 1 Gbps in bps
		t.Errorf("Expected speed 1000000000, got %d", interfaceInfo.Speed)
	}
}

func TestCreateDefaultNetworkTopology(t *testing.T) {
	topology := createDefaultNetworkTopology()

	// Verify interfaces
	if len(topology.Interfaces) != 1 {
		t.Errorf("Expected 1 interface, got %d", len(topology.Interfaces))
	}
	if topology.Interfaces[0].Name != "eth0" {
		t.Errorf("Expected interface name 'eth0', got '%s'", topology.Interfaces[0].Name)
	}
	if topology.Interfaces[0].NUMA != 0 {
		t.Errorf("Expected NUMA node 0, got %d", topology.Interfaces[0].NUMA)
	}
	if topology.Interfaces[0].Speed != 1000000000 {
		t.Errorf("Expected speed 1000000000, got %d", topology.Interfaces[0].Speed)
	}
	if topology.Interfaces[0].Driver != "virtio_net" {
		t.Errorf("Expected driver 'virtio_net', got '%s'", topology.Interfaces[0].Driver)
	}

	// Verify switches
	if len(topology.Switches) != 0 {
		t.Errorf("Expected 0 switches, got %d", len(topology.Switches))
	}
}

func TestDiscoverNetworkTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Test that discovery works (even if it returns default data)
	networkTopology, err := td.DiscoverNetworkTopology()
	if err != nil {
		t.Errorf("DiscoverNetworkTopology() failed: %v", err)
	}

	// Verify that topology was discovered
	if networkTopology == nil {
		t.Error("Network topology should not be nil")
		return
	}

	// Verify that interfaces exist
	if networkTopology.Interfaces == nil {
		t.Error("Network interfaces should not be nil")
	}
	if len(networkTopology.Interfaces) == 0 {
		t.Error("At least one network interface should be discovered")
	}

	// Verify that switches exist
	if networkTopology.Switches == nil {
		t.Error("Network switches should not be nil")
	}
}

func TestGetNetworkTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Initially should be nil
	if td.GetNetworkTopology() != nil {
		t.Error("Network topology should be nil initially")
	}

	// After discovery, should return the discovered topology
	_, err := td.DiscoverNetworkTopology()
	if err != nil {
		t.Fatalf("DiscoverNetworkTopology() failed: %v", err)
	}

	networkTopology := td.GetNetworkTopology()
	if networkTopology == nil {
		t.Error("Network topology should be available after discovery")
	}
}

// Helper functions for testing
func createTempInterfaceFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "interface_test")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	_, err = tmpFile.WriteString(content)
	if err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}

	err = tmpFile.Close()
	if err != nil {
		t.Fatalf("Failed to close temp file: %v", err)
	}

	return tmpFile.Name()
}

func createTempInterfaceDir(t *testing.T, speedFile string) string {
	interfaceDir, err := os.MkdirTemp("", "interface_dir")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}

	// Create speed file
	speedPath := interfaceDir + "/speed"
	err = os.Link(speedFile, speedPath)
	if err != nil {
		t.Fatalf("Failed to create speed file: %v", err)
	}

	return interfaceDir
}

func cleanupTempInterfaceFile(t *testing.T, filename string) {
	err := os.Remove(filename)
	if err != nil {
		t.Logf("Failed to cleanup temp file %s: %v", filename, err)
	}
}

func cleanupTempDir(t *testing.T, dirname string) {
	err := os.RemoveAll(dirname)
	if err != nil {
		t.Logf("Failed to cleanup temp directory %s: %v", dirname, err)
	}
}
