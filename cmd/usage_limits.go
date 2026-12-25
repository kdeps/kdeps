// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"fmt"
	"slices"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/usage"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// checkUsageLimits stops a run that could not count for deploy.limits: each
// model call would fail.
func checkUsageLimits(workflow *domain.Workflow) error {
	if workflow.Settings.Limits.NeedsHistory() && usage.HistoryDir() == "" {
		return fmt.Errorf("deploy.limits counts a day or a month with the usage history, and %s is off", usage.DirEnv)
	}
	return nil
}

// usageLimitWarnings names the cloud models that have no price while
// deploy.limits has a cost: their calls fail.
func usageLimitWarnings(workflow *domain.Workflow) []validator.AnalysisIssue {
	if workflow.Settings.Limits == nil || workflow.Settings.Limits.Cost == nil {
		return nil
	}
	var issues []validator.AnalysisIssue
	var seen []string
	for _, r := range workflow.Resources {
		if r.Chat == nil || r.Chat.Backend == "" || r.Chat.Model == "" || slices.Contains(seen, r.Chat.Model) {
			continue // the backend and the model come from config.yaml
		}
		if _, ok := usage.CostOf(usage.Call{Model: r.Chat.Model, Backend: r.Chat.Backend}); ok {
			continue
		}
		seen = append(seen, r.Chat.Model)
		issues = append(issues, validator.AnalysisIssue{
			ActionID: r.ActionID, Severity: "warning",
			Message: fmt.Sprintf("deploy.limits.cost: %s has no price, so its calls fail. %s",
				r.Chat.Model, usage.PriceHint(r.Chat.Model)),
		})
	}
	return issues
}
