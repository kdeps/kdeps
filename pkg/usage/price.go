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

package usage

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
)

// PricesEnv holds the prices of the models as JSON, by model name. Written as
// llm.prices in config.yaml.
const PricesEnv = "KDEPS_LLM_PRICES"

// Price is what a provider asks for a model, in USD for 1M tokens.
type Price struct {
	Input  float64 `yaml:"input"  json:"input"`
	Output float64 `yaml:"output" json:"output"`
	// Cached is the price of input that the provider reads from its prompt
	// cache. Unset: the price of other input.
	Cached *float64 `yaml:"cached,omitempty" json:"cached,omitempty"`
}

const (
	perMillion = 1e6
	costDigits = 1e9 // a cost keeps 9 decimals: less than one token of any model
)

func (p Price) cost(c Call) float64 {
	cached := p.Input
	if p.Cached != nil {
		cached = *p.Cached
	}
	usd := (float64(c.Input-c.Cached)*p.Input + float64(c.Cached)*cached + float64(c.Output)*p.Output) / perMillion
	return round(usd)
}

func round(usd float64) float64 { return math.Round(usd*costDigits) / costDigits }

// datedVersion is the end of a model name that has its release date.
const datedVersion = `-(\d{8}|\d{4}-\d{2}-\d{2})$`

// table is the price of each model, by name.
type table map[string]Price

// cost is the price of c in USD, or nil when nobody gave the price of its
// model. A model on a computer of the user costs nothing.
func (t table) cost(c Call) *float64 {
	var usd float64
	switch c.Backend {
	case "file", "gguf", "local", "ollama":
		return &usd
	}
	p, ok := t[c.Model]
	if !ok {
		p, ok = t[regexp.MustCompile(datedVersion).ReplaceAllString(c.Model, "")]
	}
	if !ok {
		return nil
	}
	usd = p.cost(c)
	return &usd
}

// CostOf is the price of a call in USD, and false when nobody gave the price
// of its model.
func CostOf(c Call) (float64, bool) {
	if usd := pricesOrNone().cost(c); usd != nil {
		return *usd, true
	}
	return 0, false
}

// pricesOrNone is for a run: wrong prices do not stop it.
func pricesOrNone() table {
	prices, _ := Prices()
	return prices
}

// PriceHint says how to give the price of model.
func PriceHint(model string) string {
	return fmt.Sprintf("Set it (USD for 1M tokens) with: kdeps config --set llm.prices.%s.input=PRICE "+
		"--set llm.prices.%s.output=PRICE, or in %s", model, model, PricesEnv)
}

// Prices is the price table of PricesEnv.
func Prices() (map[string]Price, error) {
	text := strings.TrimSpace(os.Getenv(PricesEnv))
	prices := map[string]Price{}
	if text == "" {
		return prices, nil
	}
	if err := json.Unmarshal([]byte(text), &prices); err != nil {
		return nil, fmt.Errorf(`%s is not JSON like {"model": {"input": 1, "output": 5}}: %w`, PricesEnv, err)
	}
	return prices, nil
}
