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

func TestParseMemInfo(t *testing.T) {
	// Test with mock meminfo content
	meminfoContent := `MemTotal:       8388608 kB
MemFree:        4194304 kB
MemAvailable:   6291456 kB
Buffers:          1024 kB
Cached:         2097152 kB`

	// Create a temporary file with meminfo content
	tmpFile := createTempMemInfoFile(t, meminfoContent)
	defer cleanupTempFile(t, tmpFile)

	memInfo, err := parseMemInfo(tmpFile)
	if err != nil {
		t.Fatalf("parseMemInfo() failed: %v", err)
	}

	// Verify parsed values
	expectedValues := map[string]uint64{
		"MemTotal":     8388608,
		"MemFree":      4194304,
		"MemAvailable": 6291456,
		"Buffers":      1024,
		"Cached":       2097152,
	}

	for key, expected := range expectedValues {
		if actual, exists := memInfo[key]; !exists {
			t.Errorf("Key %s not found in parsed meminfo", key)
		} else if actual != expected {
			t.Errorf("Key %s: expected %d, got %d", key, expected, actual)
		}
	}
}

func TestEstimateMemoryChannels(t *testing.T) {
	tests := []struct {
		name       string
		totalMemKB uint64
		expected   uint32
	}{
		{
			name:       "small memory",
			totalMemKB: 4 * 1024 * 1024, // 4GB
			expected:   1,
		},
		{
			name:       "medium memory",
			totalMemKB: 16 * 1024 * 1024, // 16GB
			expected:   2,
		},
		{
			name:       "large memory",
			totalMemKB: 64 * 1024 * 1024, // 64GB
			expected:   8,
		},
		{
			name:       "very large memory",
			totalMemKB: 128 * 1024 * 1024, // 128GB
			expected:   8,                 // Max 8 channels
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := estimateMemoryChannels(tt.totalMemKB)
			if result != tt.expected {
				t.Errorf("estimateMemoryChannels(%d) = %d, expected %d", tt.totalMemKB, result, tt.expected)
			}
		})
	}
}

func TestEstimateMemoryRanks(t *testing.T) {
	tests := []struct {
		name          string
		channelSizeKB uint64
		expected      uint32
	}{
		{
			name:          "small channel",
			channelSizeKB: 2 * 1024 * 1024, // 2GB
			expected:      1,
		},
		{
			name:          "medium channel",
			channelSizeKB: 8 * 1024 * 1024, // 8GB
			expected:      2,
		},
		{
			name:          "large channel",
			channelSizeKB: 16 * 1024 * 1024, // 16GB
			expected:      4,
		},
		{
			name:          "very large channel",
			channelSizeKB: 32 * 1024 * 1024, // 32GB
			expected:      4,                // Max 4 ranks
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := estimateMemoryRanks(tt.channelSizeKB)
			if result != tt.expected {
				t.Errorf("estimateMemoryRanks(%d) = %d, expected %d", tt.channelSizeKB, result, tt.expected)
			}
		})
	}
}

func TestCreateDefaultChannelsAndRanks(t *testing.T) {
	memInfo := map[string]uint64{
		"MemTotal": 8 * 1024 * 1024, // 8GB in KB
	}

	channels, ranks := createDefaultChannelsAndRanks(0, memInfo)

	// Verify channels
	if len(channels) != 1 {
		t.Errorf("Expected 1 channel, got %d", len(channels))
	}
	if channels[0].ID != 0 {
		t.Errorf("Expected channel ID 0, got %d", channels[0].ID)
	}
	if channels[0].Controller != 0 {
		t.Errorf("Expected controller 0, got %d", channels[0].Controller)
	}

	// Verify ranks
	if len(ranks) != 1 {
		t.Errorf("Expected 1 rank, got %d", len(ranks))
	}
	if ranks[0].ID != 0 {
		t.Errorf("Expected rank ID 0, got %d", ranks[0].ID)
	}
	if ranks[0].Channel != 0 {
		t.Errorf("Expected channel 0, got %d", ranks[0].Channel)
	}
	expectedSize := uint64(8 * 1024 * 1024 * 1024) // 8GB in bytes
	if ranks[0].Size != expectedSize {
		t.Errorf("Expected rank size %d, got %d", expectedSize, ranks[0].Size)
	}
}

func TestCreateDefaultMemoryTopology(t *testing.T) {
	topology := createDefaultMemoryTopology()

	// Verify controllers
	if len(topology.Controllers) != 1 {
		t.Errorf("Expected 1 controller, got %d", len(topology.Controllers))
	}
	if topology.Controllers[0].ID != 0 {
		t.Errorf("Expected controller ID 0, got %d", topology.Controllers[0].ID)
	}

	// Verify channels
	if len(topology.Channels) != 1 {
		t.Errorf("Expected 1 channel, got %d", len(topology.Channels))
	}
	if topology.Channels[0].ID != 0 {
		t.Errorf("Expected channel ID 0, got %d", topology.Channels[0].ID)
	}

	// Verify ranks
	if len(topology.Ranks) != 1 {
		t.Errorf("Expected 1 rank, got %d", len(topology.Ranks))
	}
	if topology.Ranks[0].ID != 0 {
		t.Errorf("Expected rank ID 0, got %d", topology.Ranks[0].ID)
	}
}

func TestDiscoverMemoryTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Test that discovery works (even if it returns default data)
	memoryTopology, err := td.DiscoverMemoryTopology()
	if err != nil {
		t.Errorf("DiscoverMemoryTopology() failed: %v", err)
	}

	// Verify that topology was discovered
	if memoryTopology == nil {
		t.Error("Memory topology should not be nil")
		return
	}

	// Verify that controllers exist
	if memoryTopology.Controllers == nil {
		t.Error("Memory controllers should not be nil")
	}
	if len(memoryTopology.Controllers) == 0 {
		t.Error("At least one memory controller should be discovered")
	}

	// Verify that channels exist
	if memoryTopology.Channels == nil {
		t.Error("Memory channels should not be nil")
	}

	// Verify that ranks exist
	if memoryTopology.Ranks == nil {
		t.Error("Memory ranks should not be nil")
	}
}

func TestGetMemoryTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Initially should be nil
	if td.GetMemoryTopology() != nil {
		t.Error("Memory topology should be nil initially")
	}

	// After discovery, should return the discovered topology
	_, err := td.DiscoverMemoryTopology()
	if err != nil {
		t.Fatalf("DiscoverMemoryTopology() failed: %v", err)
	}

	memoryTopology := td.GetMemoryTopology()
	if memoryTopology == nil {
		t.Error("Memory topology should be available after discovery")
	}
}

// Helper functions for testing
func createTempMemInfoFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "meminfo_test")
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

func cleanupTempFile(t *testing.T, filename string) {
	err := os.Remove(filename)
	if err != nil {
		t.Logf("Failed to cleanup temp file %s: %v", filename, err)
	}
}
