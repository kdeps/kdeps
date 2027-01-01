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

package cmd

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm"

	"github.com/spf13/cobra"
)

func newLLMModelsCmd() *cobra.Command {
	kdeps_debug.Log("enter: newLLMModelsCmd")
	var kind string
	cmd := &cobra.Command{
		Use:   "models [text]",
		Short: "List the llamafile and GGUF models that kdeps knows by name",
		Long: `List the model files that kdeps knows by name. Use a name in --model of kdeps model-server
build, in kdeps model, or in model: of a chat.

The list has one row for each model. Give a text to see the names that contain
it, with each size of a model (gemma2:9b-q5). --verbose lists every name.
kdeps upgrade models gets the newest list.

Examples:
  kdeps model --list qwen
  kdeps model --list --type llamafile
  kdeps model --list llama3 --type gguf`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			verbose, _ := cmd.Flags().GetBool("verbose")
			return runLLMModels(kind, strings.Join(args, ""), verbose)
		},
	}
	cmd.Flags().StringVar(&kind, "type", "", "Filter: llamafile | gguf | empty for both")
	return cmd
}

const (
	llmModelsPad       = 2
	llmModelsBytesPerG = 1e9
	llmModelsDLPerK    = 1000
)

// runLLMModels lists the models whose name contains text. With no text the
// list is short: one row for each model, at the size that its bare name
// gives. every lists each size of each model too (gemma2:9b-q5).
func runLLMModels(kind, text string, every bool) error {
	kdeps_debug.Log("enter: runLLMModels")
	var models []harvestModel
	switch strings.ToLower(kind) {
	case "", "all":
		models = append(llamafileModels(), ggufModels()...)
	case "llamafile", "lf":
		models = llamafileModels()
	case "gguf":
		models = ggufModels()
	default:
		return fmt.Errorf("unknown --type %q (want llamafile, gguf, or empty)", kind)
	}

	models = slices.DeleteFunc(models, func(m harvestModel) bool {
		return !strings.Contains(strings.ToLower(m.alias), strings.ToLower(text))
	})
	if len(models) == 0 {
		return fmt.Errorf("no model name contains %q: kdeps model --list lists all of them", text)
	}
	names := len(models)
	if text == "" && !every {
		models = bareModels(models)
	}
	slices.SortStableFunc(models, func(a, b harvestModel) int {
		return cmp.Or(cmp.Compare(b.kind, a.kind), cmp.Compare(a.alias, b.alias))
	})

	w := tabwriter.NewWriter(os.Stdout, 0, 0, llmModelsPad, ' ', 0)
	fmt.Fprintln(w, "TYPE\tALIAS\tPARAMS\tQUANT\tSIZE\tDOWNLOADS\tFROM")
	for _, m := range models {
		printHarvestRow(w, m.kind, m.alias, m.params, m.quant, m.size, m.downloads, m.repo)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if len(models) < names {
		fmt.Fprintf(os.Stderr, "\n%d models, each at its usual size. The other sizes of one: kdeps model --list NAME\n"+
			"All %d names: kdeps model --list --verbose. Get the newest list: kdeps upgrade models\n", len(models), names)
		return nil
	}
	fmt.Fprintf(os.Stderr, "\n%d models. Get the newest list: kdeps upgrade models\n", len(models))
	return nil
}

// bareModels keeps the rows whose name has no size after a colon (gemma2, not
// gemma2:9b-q5), and a row with a size when no row has its bare name.
func bareModels(models []harvestModel) []harvestModel {
	bare := map[string]bool{}
	for _, m := range models {
		if !strings.Contains(m.alias, ":") {
			bare[m.kind+" "+m.alias] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(models), func(m harvestModel) bool {
		name, _, sized := strings.Cut(m.alias, ":")
		return sized && bare[m.kind+" "+name]
	})
}

// harvestModel is one row of kdeps model --list.
type harvestModel struct {
	kind, alias, params, quant string
	size                       int64
	downloads                  int
	repo                       string // on HuggingFace
}

func llamafileModels() []harvestModel {
	var out []harvestModel
	for _, m := range llm.ListLlamafileMappings() {
		out = append(out, harvestModel{"LF", m.Alias, m.Params, m.Quantization, m.SizeBytes, m.Downloads, m.Repo})
	}
	return out
}

func ggufModels() []harvestModel {
	var out []harvestModel
	for _, m := range llm.ListGGUFMappings() {
		out = append(out, harvestModel{"GGUF", m.Alias, m.Params, m.Quantization, m.SizeBytes, m.Downloads, m.Repo})
	}
	return out
}

func printHarvestRow(
	w *tabwriter.Writer,
	kind, alias, params, quant string,
	sizeBytes int64,
	downloads int,
	repo string,
) {
	size := "?"
	if sizeBytes > 0 {
		size = fmt.Sprintf("%.1f GB", float64(sizeBytes)/llmModelsBytesPerG)
	}
	dl := ""
	switch {
	case downloads >= llmModelsDLPerK:
		dl = fmt.Sprintf("%dk", downloads/llmModelsDLPerK)
	case downloads > 0:
		dl = strconv.Itoa(downloads)
	}
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", kind, alias, params, quant, size, dl, repo)
}
