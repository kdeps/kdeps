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
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/usage"
)

const (
	usageFormatTable = "table"
	usageFormatJSON  = "json"
	usageFormatCSV   = "csv"
	usageColumnGap   = 2
	usageCents       = 0.01 // a smaller cost gets more digits
)

func newUsageCmd() *cobra.Command {
	var q usage.Query
	var format string
	cmd := &cobra.Command{
		Use:   "usage",
		Short: "Show the tokens and the cost of the model calls of your agents",
		Long: `Show the tokens and the cost of the model calls of your agents on this
computer. kdeps run and kdeps test write each call to ~/.kdeps/usage: the
agent, the step, the model, the number of tokens and the cost. No prompt and no
answer. KDEPS_USAGE_DIR sets another folder, and KDEPS_USAGE_DIR=off keeps none.

The cost needs the price of each model, under llm.prices in config.yaml.`,
		Example: `  kdeps usage
  kdeps usage --since today --by model
  kdeps usage --since month --by day --agent my-agent
  kdeps usage --by client --format csv`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir := usage.HistoryDir()
			if dir == "" {
				return fmt.Errorf("there is no usage history: %s is off", usage.DirEnv)
			}
			if _, err := usage.Prices(); err != nil {
				return err
			}
			report, err := usage.NewReport(dir, q, time.Now())
			if err != nil {
				return err
			}
			switch format {
			case usageFormatJSON:
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(report.Map())
			case usageFormatCSV:
				return writeUsageCSV(cmd.OutOrStdout(), report)
			case usageFormatTable:
				return writeUsageTable(cmd.OutOrStdout(), report)
			}
			return fmt.Errorf("--format %q: use table, json or csv", format)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&q.Since, "since", usage.DefaultSince, "Today, month, a number of days (7d) or a date (2026-12-01)")
	flags.StringVar(&q.By, "by", usage.DefaultBy,
		"Group by "+strings.Join(usage.Groupings(), ", ")+" (comma-separated)")
	flags.StringVar(&q.Agent, "agent", "", "Only this agent")
	flags.StringVar(&format, "format", usageFormatTable, "Output format: table, json, csv")
	addJSONFlag(cmd, &format)
	_ = cmd.RegisterFlagCompletionFunc("by",
		cobra.FixedCompletions(usage.Groupings(), cobra.ShellCompDirectiveNoFileComp))
	_ = cmd.RegisterFlagCompletionFunc("since",
		cobra.FixedCompletions([]string{"today", "7d", "30d", "month"}, cobra.ShellCompDirectiveNoFileComp))
	_ = cmd.RegisterFlagCompletionFunc("format", cobra.FixedCompletions(
		[]string{usageFormatTable, usageFormatJSON, usageFormatCSV}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func writeUsageTable(out io.Writer, r usage.Report) error {
	since := r.Since.Format(time.DateOnly)
	if r.Total.Calls == 0 {
		_, err := fmt.Fprintf(out, "No model calls since %s.\n", since)
		return err
	}
	fmt.Fprintf(out, "Since %s:\n\n", since)
	table := tabwriter.NewWriter(out, 0, 0, usageColumnGap, ' ', 0)
	fmt.Fprintf(table, "%s\tCALLS\tINPUT\tCACHED\tOUTPUT\tCOST\n", strings.ToUpper(strings.Join(r.By, "\t")))
	line := func(group []string, t usage.Totals) {
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%d\t%s\n",
			strings.Join(group, "\t"), t.Calls, t.Input, t.Cached, t.Output, usageCost(t))
	}
	for _, row := range r.Rows {
		group := make([]string, len(row.Group))
		for i, name := range row.Group {
			group[i] = name
			if name == "" {
				group[i] = "-"
			}
		}
		line(group, row.Totals)
	}
	if len(r.Rows) > 1 {
		total := make([]string, len(r.By))
		total[0] = "TOTAL"
		line(total, r.Total)
	}
	if err := table.Flush(); err != nil || len(r.NoPrice) == 0 {
		return err
	}
	_, err := fmt.Fprintf(out, `
No price for %s. Put what your provider asks (USD for 1M tokens)
in ~/.kdeps/config.yaml, and the cost shows here, also for past calls:

llm:
  prices:
    %s: {input: 0.00, output: 0.00}
`, strings.Join(r.NoPrice, ", "), r.NoPrice[0])
	return err
}

// usageCost is the cost of t for a person: "-" when no price is known, and
// "$1.20+" when some calls have none.
func usageCost(t usage.Totals) string {
	text := usageUSD(t.Cost)
	switch {
	case t.NoPrice && t.Cost == 0:
		return "-"
	case t.NoPrice:
		return text + "+"
	}
	return text
}

// usageUSD writes a small cost with more digits.
func usageUSD(usd float64) string {
	switch {
	case usd == 0 || usd >= 1:
		return fmt.Sprintf("$%.2f", usd)
	case usd >= usageCents:
		return fmt.Sprintf("$%.4f", usd)
	}
	return fmt.Sprintf("$%.6f", usd)
}

func writeUsageCSV(out io.Writer, r usage.Report) error {
	w := csv.NewWriter(out)
	_ = w.Write(append(append([]string{}, r.By...),
		"calls", "input_tokens", "cached_tokens", "output_tokens", "cost_usd"))
	for _, row := range r.Rows {
		cost := ""
		if !row.NoPrice {
			cost = strconv.FormatFloat(row.Cost, 'f', -1, 64)
		}
		number := func(n int64) string { return strconv.FormatInt(n, 10) }
		_ = w.Write(append(append([]string{}, row.Group...),
			number(row.Calls), number(row.Input), number(row.Cached), number(row.Output), cost))
	}
	w.Flush()
	return w.Error()
}
