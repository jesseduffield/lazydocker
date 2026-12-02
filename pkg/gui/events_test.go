package gui

import (
	"testing"

	"github.com/docker/docker/api/types/events"
	"github.com/stretchr/testify/assert"
)

func TestIsExecEvent(t *testing.T) {
	cases := []struct {
		eventType events.Type
		action    events.Action
		expected  bool
	}{
		{events.ContainerEventType, "exec_create: redis-cli ping", true},
		{events.ContainerEventType, "exec_start: redis-cli ping", true},
		{events.ContainerEventType, events.ActionExecDie, true},
		{events.ContainerEventType, events.ActionExecDetach, true},
		{events.ContainerEventType, events.ActionStart, false},
		{events.ContainerEventType, events.ActionDie, false},
		{events.ContainerEventType, events.ActionHealthStatusUnhealthy, false},
		{events.ImageEventType, events.ActionPull, false},
	}

	for _, c := range cases {
		assert.Equal(t, c.expected, isExecEvent(events.Message{Type: c.eventType, Action: c.action}), "%s %s", c.eventType, c.action)
	}
}
