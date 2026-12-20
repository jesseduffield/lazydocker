package gui

import (
	"testing"
	"time"

	"github.com/jesseduffield/gocui"
	"github.com/stretchr/testify/assert"
)

func TestLogsSince(t *testing.T) {
	now := time.Date(2024, 3, 10, 12, 0, 0, 0, time.UTC)
	recentClear := now.Add(-5 * time.Minute)
	oldClear := now.Add(-1 * time.Hour)

	scenarios := []struct {
		name       string
		configured string
		clearedAt  time.Time
		cleared    bool
		expected   string
	}{
		{
			name:       "not cleared, nothing configured",
			configured: "",
			expected:   "",
		},
		{
			name:       "not cleared, configured value is returned",
			configured: "60m",
			expected:   "60m",
		},
		{
			name:       "cleared, nothing configured",
			configured: "",
			clearedAt:  recentClear,
			cleared:    true,
			expected:   formatLogsTimestamp(recentClear),
		},
		{
			name:       "cleared after the configured window starts",
			configured: "60m",
			clearedAt:  recentClear,
			cleared:    true,
			expected:   formatLogsTimestamp(recentClear),
		},
		{
			name:       "cleared before the configured window starts",
			configured: "1s",
			clearedAt:  oldClear,
			cleared:    true,
			expected:   "1s",
		},
		{
			name:       "cleared before a configured absolute time",
			configured: now.Add(-1 * time.Minute).UTC().Format(time.RFC3339),
			clearedAt:  oldClear,
			cleared:    true,
			expected:   now.Add(-1 * time.Minute).UTC().Format(time.RFC3339),
		},
		{
			name:       "unparseable configured value",
			configured: "garbage",
			clearedAt:  recentClear,
			cleared:    true,
			expected:   formatLogsTimestamp(recentClear),
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.EqualValues(t, s.expected, logsSince(s.configured, s.clearedAt, s.cleared, now))
		})
	}
}

func TestClearLogsBindingKey(t *testing.T) {
	assert.EqualValues(t, "ctrl+l", (&Binding{Key: gocui.KeyCtrlL}).GetKey())
}
