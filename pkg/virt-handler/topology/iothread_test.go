package topology

import (
	"testing"
)

func TestDiscoverIOThreadTopology(t *testing.T) {
	td := NewTopologyDiscovery()

	// Test that discovery works with our implementation
	iothreadTopology, err := td.DiscoverIOThreadTopology()
	if err != nil {
		t.Errorf("DiscoverIOThreadTopology() failed: %v", err)
	}

	// Verify that topology was discovered
	if iothreadTopology == nil {
		t.Error("I/O Thread topology should not be nil")
		return
	}

	// Verify that policies are available
	if len(iothreadTopology.Policies) == 0 {
		t.Error("I/O Thread policies should be available")
	}

	// Verify that affinities are available
	if len(iothreadTopology.Affinities) == 0 {
		t.Error("I/O Thread affinities should be available")
	}
}

func TestParseCPUAffinity(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []uint32
	}{
		{
			name:     "single CPU",
			input:    "0",
			expected: []uint32{0},
		},
		{
			name:     "multiple CPUs",
			input:    "0,1,2",
			expected: []uint32{0, 1, 2},
		},
		{
			name:     "CPU range",
			input:    "0-3",
			expected: []uint32{0, 1, 2, 3},
		},
		{
			name:     "mixed format",
			input:    "0,2-4,6",
			expected: []uint32{0, 2, 3, 4, 6},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []uint32{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseCPUAffinity(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("parseCPUAffinity(%s) = %v, expected %v", tt.input, result, tt.expected)
				return
			}
			for i, cpu := range result {
				if cpu != tt.expected[i] {
					t.Errorf("parseCPUAffinity(%s) = %v, expected %v", tt.input, result, tt.expected)
					return
				}
			}
		})
	}
}

func TestGetStandardIOThreadPolicies(t *testing.T) {
	policies := getStandardIOThreadPolicies()

	// Verify that we have the expected policies
	expectedPolicies := []string{"shared", "auto", "supplementalPool"}
	if len(policies) != len(expectedPolicies) {
		t.Errorf("Expected %d policies, got %d", len(expectedPolicies), len(policies))
		return
	}

	for i, expectedPolicy := range expectedPolicies {
		if policies[i].Type != expectedPolicy {
			t.Errorf("Expected policy %d to be %s, got %s", i, expectedPolicy, policies[i].Type)
		}
	}
}

func TestCreateDefaultIOThreadTopology(t *testing.T) {
	topology := createDefaultIOThreadTopology()

	// Verify that default topology is created
	if topology == nil {
		t.Error("Default I/O Thread topology should not be nil")
		return
	}

	// Verify that it has at least one pool
	if len(topology.Pools) == 0 {
		t.Error("Default I/O Thread topology should have at least one pool")
	}

	// Verify that it has policies
	if len(topology.Policies) == 0 {
		t.Error("Default I/O Thread topology should have policies")
	}

	// Verify that it has affinities
	if len(topology.Affinities) == 0 {
		t.Error("Default I/O Thread topology should have affinities")
	}
}
