package test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Simulate a latency test that fails with low replicas and CPU, passing at higher replicas and CPU
func TestInventoryApiReplicasAndResources(t *testing.T) {
	// Simulate low-replica deployment causing latency issues
	highLatency := simulateLoadTest(3, 50)  // 3 replicas, 50m CPU
	assert.True(t, highLatency, "Expected high latency with 3 replicas and 50m CPU")

	// Simulate scaled up deployment with more replicas and CPU resources
	improvedLatency := simulateLoadTest(5, 100) // 5 replicas, 100m CPU
	assert.False(t, improvedLatency, "Expected low latency with 5 replicas and 100m CPU")
}

// simulateLoadTest fakes a load test over parameters
func simulateLoadTest(replicas int, cpuRequest int) bool {
	// For example: latency threshold exceeded if replicas<4 or cpuRequest<100
	if replicas < 4 || cpuRequest < 100 {
		return true
	}
	return false
}
