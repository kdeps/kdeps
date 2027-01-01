// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package runstate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/runstate"
)

func TestListeningWatch(t *testing.T) {
	var seen []string
	runstate.Listening("127.0.0.1:1")
	runstate.WatchListening(func(addr string) { seen = append(seen, addr) })
	runstate.Listening("127.0.0.1:2")
	assert.Equal(t, []string{"127.0.0.1:1", "127.0.0.1:2"}, seen[len(seen)-2:],
		"a watch gets the addresses that are open now, then each new one")
}
