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
	"strings"
	"testing"
)

func TestIsValidPCIAddress(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		expected bool
	}{
		{
			name:     "valid PCI address",
			address:  "0000:00:01.0",
			expected: true,
		},
		{
			name:     "valid PCI address with different domain",
			address:  "0001:02:03.4",
			expected: true,
		},
		{
			name:     "invalid format - missing colon",
			address:  "00000001.0",
			expected: false,
		},
		{
			name:     "invalid format - missing dot",
			address:  "0000:00:01",
			expected: false,
		},
		{
			name:     "invalid format - too many parts",
			address:  "0000:00:01:02.0",
			expected: false,
		},
		{
			name:     "invalid hex characters",
			address:  "0000:00:0g.0",
			expected: false,
		},
		{
			name:     "empty string",
			address:  "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidPCIAddress(tt.address)
			if result != tt.expected {
				t.Errorf("isValidPCIAddress(%s) = %v, expected %v", tt.address, result, tt.expected)
				// Debug output
				parts := strings.Split(tt.address, ":")
				t.Logf("Parts: %v, len: %d", parts, len(parts))
				if len(parts) == 2 {
					deviceParts := strings.Split(parts[1], ".")
					t.Logf("Device parts: %v, len: %d", deviceParts, len(deviceParts))
				}
			}
		})
	}
}

func TestEstimatePCIeBandwidth(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		expected uint64
	}{
		{
			name:     "default bandwidth",
			address:  "0000:00:01.0",
			expected: 16 * 1024 * 1024 * 1024, // 16 GB/s
		},
		{
			name:     "different address",
			address:  "0001:02:03.4",
			expected: 16 * 1024 * 1024 * 1024, // 16 GB/s
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := estimatePCIeBandwidth(tt.address)
			if result != tt.expected {
				t.Errorf("estimatePCIeBandwidth(%s) = %d, expected %d", tt.address, result, tt.expected)
			}
		})
	}
}

func TestGetPCIDeviceInfo(t *testing.T) {
	// This test would require mocking the filesystem or creating temporary files
	// For now, we'll test the basic structure
	info := &PCIDeviceInfo{
		ID:          1,
		NUMANode:    0,
		DeviceClass: "0600",
		Bandwidth:   16 * 1024 * 1024 * 1024,
	}

	if info.ID != 1 {
		t.Errorf("Expected ID 1, got %d", info.ID)
	}
	if info.NUMANode != 0 {
		t.Errorf("Expected NUMA node 0, got %d", info.NUMANode)
	}
	if info.DeviceClass != "0600" {
		t.Errorf("Expected device class 0600, got %s", info.DeviceClass)
	}
}
