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

package cmd

import (
	"github.com/spf13/cobra"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// newStoreCmd is kdeps store: what a person needs to buy and to sell paid
// packages on kdeps.io.
func newStoreCmd() *cobra.Command {
	kdeps_debug.Log("enter: newStoreCmd")
	c := &cobra.Command{
		Use:   "store",
		Short: "Buy paid packages, and see what you sell",
		Long: `Buy paid packages on kdeps.io, and see what you sell there.

To buy: kdeps store buy NAME shows the price and the page to pay. kdeps.io
sends a license key to your email: kdeps store activate saves it, and then
kdeps install NAME works. kdeps store trust NAME lets it run without asking.

To sell: kdeps store seller login, then kdeps publish FILE --monthly PRICE.

Free packages need none of this.`,
	}
	activate, deactivate := newLoginCmd(), newLogoutCmd()
	activate.Use, deactivate.Use = "activate", "deactivate"
	c.AddCommand(newBuyCmd(), activate, deactivate, newLicenseCmd(), newTrustCmd(), newSellerCmd())
	return c
}
