package analytics

import (
	"testing"
)

func TestCollector_Collect(t *testing.T) {
	tests := []struct {
		name               string
		maxTagCardinality  int
		metricName         string
		tags               map[string]string
		value              float64
		expectedErr        string
	}{
		{
			name:               "within limit",
			maxTagCardinality:  100,
			metricName:        "test.metric",
			tags:              map[string]string{"tag1": "value1", "tag2": "value2"},
			value:              123.45,
			expectedErr:        "", 
		},
		{
			name:               "exceeds limit",
			maxTagCardinality:  1,
			metricName:        "test.metric",
			tags:              map[string]string{"tag1": "value1", "tag2": "value2"},
			value:              123.45,
			expectedErr:        "metric test.metric rejected: tag cardinality (2) exceeds limit (1)", 
		},
		{
			name:               "custom limit",
			maxTagCardinality:  5,
			metricName:        "test.metric",
			tags:              map[string]string{"tag1": "value1", "tag2": "value2", "tag3": "value3", "tag4": "value4", "tag5": "value5"},
			value:              123.45,
			expectedErr:        "", 
		},
		{
			name:               "custom limit exceeded",
			maxTagCardinality:  5,
			metricName:        "test.metric",
			tags:              map[string]string{"tag1": "value1", "tag2": "value2", "tag3": "value3", "tag4": "value4", "tag5": "value5", "tag6": "value6"},
			value:              123.45,
			expectedErr:        "metric test.metric rejected: tag cardinality (6) exceeds limit (5)", 
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCollector(tt.maxTagCardinality)
			err := c.Collect(tt.metricName, tt.tags, tt.value)
			if err!= nil {
				if tt.expectedErr == "" {
					t.Errorf("Collect() error = %v, want nil", err)
					return
				}
				if!strings.Contains(err.Error(), tt.expectedErr) {
					t.Errorf("Collect() error = %v, want %q", err, tt.expectedErr)
				}
			} else {
				if tt.expectedErr!= "" {
					t.Errorf("Collect() error = nil, want %q", tt.expectedErr)
				}
			}
		})
	}
}
