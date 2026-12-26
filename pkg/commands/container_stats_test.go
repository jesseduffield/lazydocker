package commands

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateContainerCPUPercentage(t *testing.T) {
	container := &ContainerStats{}
	container.CPUStats.CPUUsage.TotalUsage = 10
	container.CPUStats.SystemCPUUsage = 10
	container.PrecpuStats.CPUUsage.TotalUsage = 5
	container.PrecpuStats.SystemCPUUsage = 2

	assert.EqualValues(t, 62.5, container.CalculateContainerCPUPercentage())
}

func TestCalculateContainerCPUPercentageEdgeCases(t *testing.T) {
	tests := []struct {
		name           string
		totalUsage     int64
		preTotalUsage  int64
		systemUsage    int64
		preSystemUsage int64
		expected       float64
	}{
		{
			name:           "zero system delta with positive cpu delta",
			totalUsage:     10,
			preTotalUsage:  5,
			systemUsage:    100,
			preSystemUsage: 100,
			expected:       0,
		},
		{
			name:           "negative cpu delta",
			totalUsage:     5,
			preTotalUsage:  10,
			systemUsage:    110,
			preSystemUsage: 100,
			expected:       0,
		},
		{
			name:           "negative system delta",
			totalUsage:     10,
			preTotalUsage:  5,
			systemUsage:    90,
			preSystemUsage: 100,
			expected:       0,
		},
		{
			name:           "zero deltas",
			totalUsage:     0,
			preTotalUsage:  0,
			systemUsage:    0,
			preSystemUsage: 0,
			expected:       0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := &ContainerStats{}
			s.CPUStats.CPUUsage.TotalUsage = tc.totalUsage
			s.PrecpuStats.CPUUsage.TotalUsage = tc.preTotalUsage
			s.CPUStats.SystemCPUUsage = tc.systemUsage
			s.PrecpuStats.SystemCPUUsage = tc.preSystemUsage
			assert.EqualValues(t, tc.expected, s.CalculateContainerCPUPercentage())
		})
	}
}

func TestCalculateContainerMemoryUsage(t *testing.T) {
	tests := []struct {
		name     string
		usage    int
		limit    int64
		expected float64
	}{
		{
			name:     "normal ratio",
			usage:    50,
			limit:    200,
			expected: 25.0,
		},
		{
			name:     "zero limit with positive usage",
			usage:    50,
			limit:    0,
			expected: 0,
		},
		{
			name:     "negative limit",
			usage:    50,
			limit:    -100,
			expected: 0,
		},
		{
			name:     "negative usage",
			usage:    -10,
			limit:    200,
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := &ContainerStats{}
			s.MemoryStats.Usage = tc.usage
			s.MemoryStats.Limit = tc.limit
			assert.EqualValues(t, tc.expected, s.CalculateContainerMemoryUsage())
		})
	}
}

func TestEraseOldHistory(t *testing.T) {
	now := time.Now()
	old1 := &RecordedStats{RecordedAt: now.Add(-10 * time.Minute)}
	old2 := &RecordedStats{RecordedAt: now.Add(-5 * time.Minute)}
	fresh1 := &RecordedStats{RecordedAt: now.Add(-10 * time.Second)}
	fresh2 := &RecordedStats{RecordedAt: now.Add(-5 * time.Second)}

	t.Run("partial eviction shifts surviving entries and clears tail", func(t *testing.T) {
		backing := []*RecordedStats{old1, old2, fresh1, fresh2}
		c := &Container{StatHistory: backing}
		c.eraseOldHistory(time.Minute)

		assert.Equal(t, []*RecordedStats{fresh1, fresh2}, c.StatHistory)
		assert.Nil(t, backing[2])
		assert.Nil(t, backing[3])
	})

	t.Run("all expired clears slice", func(t *testing.T) {
		backing := []*RecordedStats{old1, old2}
		c := &Container{StatHistory: backing}
		c.eraseOldHistory(time.Minute)

		assert.Empty(t, c.StatHistory)
		assert.Nil(t, backing[0])
		assert.Nil(t, backing[1])
	})

	t.Run("zero maxDuration retains all entries", func(t *testing.T) {
		c := &Container{StatHistory: []*RecordedStats{old1, fresh1}}
		c.eraseOldHistory(0)

		assert.Equal(t, []*RecordedStats{old1, fresh1}, c.StatHistory)
	})
}
