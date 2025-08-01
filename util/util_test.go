package util

import (
	"testing"
	"time"
)

func TestGetIntOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		value        int
		defaultValue int
		expected     int
	}{
		{
			name:         "positive value",
			value:        10,
			defaultValue: 5,
			expected:     10,
		},
		{
			name:         "zero value",
			value:        0,
			defaultValue: 5,
			expected:     5,
		},
		{
			name:         "negative value",
			value:        -1,
			defaultValue: 5,
			expected:     5,
		},
		{
			name:         "default value",
			value:        0,
			defaultValue: 100,
			expected:     100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetIntOrDefault(tt.value, tt.defaultValue)
			if result != tt.expected {
				t.Errorf(
					"GetIntOrDefault(%d, %d) = %d, want %d",
					tt.value,
					tt.defaultValue,
					result,
					tt.expected,
				)
			}
		})
	}
}

func TestGetDurationOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		value        time.Duration
		defaultValue time.Duration
		expected     time.Duration
	}{
		{
			name:         "positive duration",
			value:        10 * time.Second,
			defaultValue: 5 * time.Second,
			expected:     10 * time.Second,
		},
		{
			name:         "zero duration",
			value:        0,
			defaultValue: 5 * time.Second,
			expected:     5 * time.Second,
		},
		{
			name:         "negative duration",
			value:        -1 * time.Second,
			defaultValue: 5 * time.Second,
			expected:     5 * time.Second,
		},
		{
			name:         "default duration",
			value:        0,
			defaultValue: 30 * time.Second,
			expected:     30 * time.Second,
		},
		{
			name:         "millisecond duration",
			value:        100 * time.Millisecond,
			defaultValue: 50 * time.Millisecond,
			expected:     100 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetDurationOrDefault(tt.value, tt.defaultValue)
			if result != tt.expected {
				t.Errorf(
					"GetDurationOrDefault(%v, %v) = %v, want %v",
					tt.value,
					tt.defaultValue,
					result,
					tt.expected,
				)
			}
		})
	}
}

func TestGetIntOrDefault_EdgeCases(t *testing.T) {
	tests := []struct {
		name         string
		value        int
		defaultValue int
		expected     int
	}{
		{
			name:         "max int value",
			value:        2147483647,
			defaultValue: 0,
			expected:     2147483647,
		},
		{
			name:         "min int value",
			value:        -2147483648,
			defaultValue: 0,
			expected:     0, // Should return default for negative
		},
		{
			name:         "both zero",
			value:        0,
			defaultValue: 0,
			expected:     0,
		},
		{
			name:         "large default",
			value:        0,
			defaultValue: 999999,
			expected:     999999,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetIntOrDefault(tt.value, tt.defaultValue)
			if result != tt.expected {
				t.Errorf(
					"GetIntOrDefault(%d, %d) = %d, want %d",
					tt.value,
					tt.defaultValue,
					result,
					tt.expected,
				)
			}
		})
	}
}

func TestGetDurationOrDefault_EdgeCases(t *testing.T) {
	tests := []struct {
		name         string
		value        time.Duration
		defaultValue time.Duration
		expected     time.Duration
	}{
		{
			name:         "max duration",
			value:        24 * time.Hour,
			defaultValue: 1 * time.Hour,
			expected:     24 * time.Hour,
		},
		{
			name:         "negative duration",
			value:        -1 * time.Hour,
			defaultValue: 1 * time.Hour,
			expected:     1 * time.Hour,
		},
		{
			name:         "both zero",
			value:        0,
			defaultValue: 0,
			expected:     0,
		},
		{
			name:         "microsecond precision",
			value:        100 * time.Microsecond,
			defaultValue: 50 * time.Microsecond,
			expected:     100 * time.Microsecond,
		},
		{
			name:         "nanosecond precision",
			value:        100 * time.Nanosecond,
			defaultValue: 50 * time.Nanosecond,
			expected:     100 * time.Nanosecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetDurationOrDefault(tt.value, tt.defaultValue)
			if result != tt.expected {
				t.Errorf(
					"GetDurationOrDefault(%v, %v) = %v, want %v",
					tt.value,
					tt.defaultValue,
					result,
					tt.expected,
				)
			}
		})
	}
}

func TestGetIntOrDefault_Performance(t *testing.T) {
	// Test performance with many iterations
	for i := 0; i < 1000; i++ {
		result := GetIntOrDefault(i, 100)
		if i > 0 && result != i {
			t.Errorf("GetIntOrDefault(%d, 100) = %d, want %d", i, result, i)
		}
		if i <= 0 && result != 100 {
			t.Errorf("GetIntOrDefault(%d, 100) = %d, want 100", i, result)
		}
	}
}

func TestGetDurationOrDefault_Performance(t *testing.T) {
	// Test performance with many iterations
	for i := 0; i < 1000; i++ {
		duration := time.Duration(i) * time.Millisecond
		result := GetDurationOrDefault(duration, 100*time.Millisecond)
		if i > 0 && result != duration {
			t.Errorf("GetDurationOrDefault(%v, 100ms) = %v, want %v", duration, result, duration)
		}
		if i <= 0 && result != 100*time.Millisecond {
			t.Errorf("GetDurationOrDefault(%v, 100ms) = %v, want 100ms", duration, result)
		}
	}
}
