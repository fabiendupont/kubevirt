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

func TestParseCacheSize(t *testing.T) {
	tests := []struct {
		name     string
		sizeStr  string
		expected uint64
		hasError bool
	}{
		{
			name:     "32K cache size",
			sizeStr:  "32K",
			expected: 32 * 1024,
			hasError: false,
		},
		{
			name:     "1M cache size",
			sizeStr:  "1M",
			expected: 1024 * 1024,
			hasError: false,
		},
		{
			name:     "2G cache size",
			sizeStr:  "2G",
			expected: 2 * 1024 * 1024 * 1024,
			hasError: false,
		},
		{
			name:     "512 bytes",
			sizeStr:  "512",
			expected: 512,
			hasError: false,
		},
		{
			name:     "empty string",
			sizeStr:  "",
			expected: 0,
			hasError: true,
		},
		{
			name:     "invalid format",
			sizeStr:  "abc",
			expected: 0,
			hasError: true,
		},
		{
			name:     "unknown unit",
			sizeStr:  "1X",
			expected: 0,
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseCacheSize(tt.sizeStr)
			if tt.hasError {
				if err == nil {
					t.Errorf("parseCacheSize(%s) expected error, got nil", tt.sizeStr)
				}
			} else {
				if err != nil {
					t.Errorf("parseCacheSize(%s) unexpected error: %v", tt.sizeStr, err)
				}
				if result != tt.expected {
					t.Errorf("parseCacheSize(%s) = %d, expected %d", tt.sizeStr, result, tt.expected)
				}
			}
		})
	}
}

func TestParseAssociativity(t *testing.T) {
	tests := []struct {
		name     string
		assocStr string
		expected string
	}{
		{
			name:     "fully associative",
			assocStr: "0",
			expected: "fully-associative",
		},
		{
			name:     "direct mapped",
			assocStr: "1",
			expected: "direct",
		},
		{
			name:     "4-way associative",
			assocStr: "4",
			expected: "4-way associative",
		},
		{
			name:     "8-way associative",
			assocStr: "8",
			expected: "8-way associative",
		},
		{
			name:     "empty string",
			assocStr: "",
			expected: "unknown",
		},
		{
			name:     "invalid number",
			assocStr: "abc",
			expected: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseAssociativity(tt.assocStr)
			if result != tt.expected {
				t.Errorf("parseAssociativity(%s) = %s, expected %s", tt.assocStr, result, tt.expected)
			}
		})
	}
}

func TestDetermineSharedCPUs(t *testing.T) {
	// Test with mock cache data
	caches := []CacheInfo{
		{
			ID:    0,
			Level: 1,
			NUMA:  0,
		},
		{
			ID:    1,
			Level: 1,
			NUMA:  1,
		},
	}

	sharedCPUs := determineSharedCPUs(1, caches)
	if len(sharedCPUs) != 2 {
		t.Errorf("determineSharedCPUs() returned %d CPUs, expected 2", len(sharedCPUs))
	}
}

func TestDetermineCacheNUMANode(t *testing.T) {
	tests := []struct {
		name     string
		caches   []CacheInfo
		expected uint32
	}{
		{
			name: "single cache",
			caches: []CacheInfo{
				{NUMA: 0},
			},
			expected: 0,
		},
		{
			name: "multiple caches",
			caches: []CacheInfo{
				{NUMA: 1},
				{NUMA: 2},
			},
			expected: 1,
		},
		{
			name:     "no caches",
			caches:   []CacheInfo{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := determineCacheNUMANode(tt.caches)
			if result != tt.expected {
				t.Errorf("determineCacheNUMANode() = %d, expected %d", result, tt.expected)
			}
		})
	}
}

func TestDiscoverCacheTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Test that discovery works (even if it returns stub data)
	cacheTopology, err := td.DiscoverCacheTopology()
	if err != nil {
		t.Errorf("DiscoverCacheTopology() failed: %v", err)
	}

	// Verify that topology was discovered
	if cacheTopology == nil {
		t.Error("Cache topology should not be nil")
		return
	}

	// Verify that levels slice exists
	if cacheTopology.Levels == nil {
		t.Error("Cache levels should not be nil")
	}
}

func TestGetCacheTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Initially should be nil
	if td.GetCacheTopology() != nil {
		t.Error("Cache topology should be nil initially")
	}

	// After discovery, should return the discovered topology
	_, err := td.DiscoverCacheTopology()
	if err != nil {
		t.Fatalf("DiscoverCacheTopology() failed: %v", err)
	}

	cacheTopology := td.GetCacheTopology()
	if cacheTopology == nil {
		t.Error("Cache topology should be available after discovery")
	}
}
