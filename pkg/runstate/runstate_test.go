// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package runstate_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/runstate"
)

func TestBeginWatch(t *testing.T) {
	var mu sync.Mutex
	var seen []bool
	runstate.Watch(func(busy bool) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, busy)
	})
	assert.False(t, runstate.Busy())
	end1 := runstate.Begin()
	end2 := runstate.Begin() // nested work: no new change
	assert.True(t, runstate.Busy())
	end1()
	end1() // a second call does nothing
	assert.True(t, runstate.Busy(), "one piece of work is still in progress")
	end2()
	assert.False(t, runstate.Busy())
	assert.Equal(t, []bool{false, true, false}, seen, "a watch sees the state now, then each change")
}
