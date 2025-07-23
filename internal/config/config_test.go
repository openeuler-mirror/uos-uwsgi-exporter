package config

import (
	"testing"
)

func TestParseCommaSeparated(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"", []string{}},
		{"a", []string{"a"}},
		{"a,b", []string{"a", "b"}},
		{"a, b", []string{"a", "b"}},
		{" a , b ", []string{"a", "b"}},
		{"a,b,c", []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		result := parseCommaSeparated(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("parseCommaSeparated(%q) = %v, want %v", tt.input, result, tt.expected)
			continue
		}
		for i, v := range result {
			if v != tt.expected[i] {
				t.Errorf("parseCommaSeparated(%q)[%d] = %v, want %v", tt.input, i, v, tt.expected[i])
			}
		}
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		config *Config
		valid  bool
	}{
		{
			&Config{Port: 8080, Sockets: []string{"/tmp/sock"}},
			true,
		},
		{
			&Config{Port: 0, Sockets: []string{"/tmp/sock"}},
			false,
		},
		{
			&Config{Port: 65536, Sockets: []string{"/tmp/sock"}},
			false,
		},
		{
			&Config{Port: 8080, Sockets: []string{}},
			false,
		},
	}

	for _, tt := range tests {
		err := tt.config.Validate()
		if tt.valid && err != nil {
			t.Errorf("Config %+v should be valid, got error: %v", tt.config, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("Config %+v should be invalid, got no error", tt.config)
		}
	}
}
