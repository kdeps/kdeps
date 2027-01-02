// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package iso

import (
	"context"
)

type mockRunnerForCoverage struct{}

func (m *mockRunnerForCoverage) Build(_ context.Context, _, _, _, _, _ string) error {
	return nil
}

func (m *mockRunnerForCoverage) CacheImport(_ context.Context, _ string) error {
	return nil
}
