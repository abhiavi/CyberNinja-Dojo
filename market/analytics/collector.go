package analytics

import (
	"errors"
	"fmt"
	"strings"
)

const defaultMaxTagCardinality = 100

type Collector struct {
	maxTagCardinality int
}

func NewCollector(maxTagCardinality int) *Collector {
	if maxTagCardinality <= 0 {
		maxTagCardinality = defaultMaxTagCardinality
	}
	return &Collector{
		maxTagCardinality: maxTagCardinality,
	}
}

func (c *Collector) Collect(metricName string, tags map[string]string, value float64) error {
	if len(tags) > c.maxTagCardinality {
		return fmt.Errorf("metric %s rejected: tag cardinality (%d) exceeds limit (%d)", metricName, len(tags), c.maxTagCardinality)
	}

	// Existing collection logic here
	//...
	
	return nil
}
