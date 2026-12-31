// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package live

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/events"
)

func TestFeed_SlowSubscriberDoesNotBlock(t *testing.T) {
	f := NewFeed()
	_, ch, unsubscribe := f.subscribe()
	defer unsubscribe()
	for range feedHistory + 10 {
		f.Emit(events.ResourceStarted("wf", "a", "exec"))
	}
	assert.Len(t, ch, feedHistory, "the channel is full; the rest were dropped, not blocked")
	assert.Len(t, f.hist, feedHistory)
	var b *Feeds
	assert.Nil(t, b.Get("x"), "a nil feed set has no feeds")
}
