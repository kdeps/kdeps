// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package license

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	hiddenPath = "/api/v1/market/hidden"
	// hiddenTimeout is short: an install must not wait long for a list
	// that it can do without.
	hiddenTimeout = 3 * time.Second
)

// Hidden is the name of each free package that Kdeps hid on kdeps.io while
// it looks at a problem that was reported with it. kdeps asks for the whole
// list, never for one name, so kdeps.io does not learn what a person
// installs. The call needs no key.
func Hidden(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BaseURL()+hiddenPath, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: hiddenTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("reach the marketplace: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the marketplace answered status %d", resp.StatusCode)
	}
	var out struct {
		Hidden []string `json:"hidden"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&out); err != nil {
		return nil, fmt.Errorf("read the marketplace answer: %w", err)
	}
	return out.Hidden, nil
}
