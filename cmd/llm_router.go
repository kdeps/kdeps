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
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/infra/filelock"
	"github.com/kdeps/kdeps/v3/pkg/llmserver/clientconfig"
	llmexport "github.com/kdeps/kdeps/v3/pkg/llmserver/export"
	"github.com/kdeps/kdeps/v3/pkg/llmserver/recipe"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// llmRouterFolder is the default folder of the files of the router.
const llmRouterFolder = "llm-router"

const (
	// llmRouterCheckTimeout is how long kdeps waits for the answer of a model server.
	llmRouterCheckTimeout = 2 * time.Second
	// llmRouterWatchEvery is how often --watch asks each server.
	llmRouterWatchEvery = 5 * time.Second
	// llmRouterWatchShortest is the shortest --watch-every: the servers get a request each time.
	llmRouterWatchShortest = time.Second
	// llmRouterWatchFails is how many checks in a row with no answer take a server out.
	llmRouterWatchFails = 2
)

type llmRouterFlags struct {
	Engine  string
	Model   string
	Servers []string
	Prefill []string
	Port    int
	Output  string
	Start   bool
	Watch   bool
	Every   time.Duration
}

const llmRouterLong = `Put the llm-d router in front of model servers that run on plain computers,
with no Kubernetes. Clients call one address. The router sends each request to
the server with the least work, and a prompt with the same start to the server
that has it in its cache.

kdeps writes the files of the router into a folder. --start also starts it on
this computer with Docker Compose (Linux).

To add or remove a server, run the command again with the new list. A running
router reads the new list by itself: it does not start again.

The router reads the load of vllm, sglang and llama.cpp servers, and sends
nothing to one that stopped. For other engines, and for a llama.cpp server
with an API key, it counts its own requests only. --watch makes
kdeps stay and ask each server for its health page: a server that stopped
leaves the list of the router, and comes back when it answers again.

With --prefill-server, the work on a request is split: a prefill server reads
the prompt and a --server writes the answer. Start them with
kdeps model-server run --role prefill and --role decode (vllm).

It needs no project.

Examples:
  # Write the files of the router into the folder llm-router
  kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
    --server 10.0.0.10:8000 --server 10.0.0.11:8000

  # Also start the router on this computer
  kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
    --server 10.0.0.10:8000 --server 10.0.0.11:8000 --start`

func newLLMRouterCmd() *cobra.Command {
	kdeps_debug.Log("enter: newLLMRouterCmd")
	f := &llmRouterFlags{}
	cmd := &cobra.Command{
		Use:   "router",
		Short: "Put the llm-d router in front of model servers, with no Kubernetes",
		Long:  llmRouterLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runLLMRouter(cmd, f)
		},
	}
	cmd.Flags().StringVar(&f.Engine, "engine", "", llmEngineUsage)
	cmd.Flags().StringVar(&f.Model, "model", "",
		"Model that the servers serve, for the client settings that kdeps shows")
	cmd.Flags().StringSliceVar(&f.Servers, "server", nil,
		"A model server, as HOST or HOST:PORT (default port: the port of the engine). Give it for each server")
	cmd.Flags().StringSliceVar(&f.Prefill, "prefill-server", nil,
		"A vllm server that only reads prompts (run --role prefill). Then each --server is a run --role decode")
	cmd.Flags().IntVarP(&f.Port, "port", "p", llmexport.DefaultStandaloneRouterPort,
		"Port where clients call the router")
	cmd.Flags().StringVarP(&f.Output, "output", "o", llmRouterFolder, "Folder for the files of the router")
	cmd.Flags().BoolVar(&f.Start, "start", false, "Start the router on this computer with Docker Compose")
	cmd.Flags().BoolVar(&f.Watch, "watch", false,
		"Stay, and keep a server that stopped out of the list of the router until it answers again")
	cmd.Flags().DurationVar(&f.Every, "watch-every", llmRouterWatchEvery, "How often --watch asks each server")
	groupFlags(cmd, "Files and port", "output", "port")
	groupFlags(cmd, "Servers that stop", "watch", "watch-every")
	groupFlags(cmd, "Prompt and answer on two servers", "prefill-server")
	_ = cmd.MarkFlagRequired("engine")
	_ = cmd.MarkFlagRequired("server")
	return cmd
}

func runLLMRouter(cmd *cobra.Command, f *llmRouterFlags) error {
	kdeps_debug.Log("enter: runLLMRouter")
	entry, err := llmRecipe(cmd, f.Engine)
	if err != nil {
		return err
	}
	r := &entry.Recipe
	router, err := llmexport.GenerateStandaloneRouter(llmexport.StandaloneRouterOptions{
		Recipe: r, Servers: f.Servers, PrefillServers: f.Prefill, Port: f.Port,
	})
	if err != nil {
		return err
	}
	if f.Watch && f.Every < llmRouterWatchShortest {
		return fmt.Errorf("--watch-every %s is too short: use %s or more", f.Every, llmRouterWatchShortest)
	}
	if f.Start {
		if err = checkDocker(cmd.Context()); err != nil {
			return err
		}
	}
	if err = writeRouterFiles(f.Output, router.Files); err != nil {
		return err
	}
	out, w := cmd.OutOrStdout(), cmd.ErrOrStderr()
	fmt.Fprintf(out, "Wrote the router for %d model servers to %s\n", len(router.Servers), f.Output)

	printRouterNotes(cmd, f, r, router.Servers)
	compose := filepath.Join(f.Output, llmexport.StandaloneComposeFile)
	if f.Start {
		if err = startRouter(cmd, compose); err != nil {
			return err
		}
		fmt.Fprintln(w, notices.Text("llm.router.started", "compose", compose))
	} else {
		fmt.Fprintln(w, notices.Text("llm.router.next", "compose", compose))
	}
	if hint, emitErr := clientconfig.Emit(clientconfig.Options{
		BaseURL: fmt.Sprintf("http://127.0.0.1:%d%s", router.Port, r.API.BasePath),
		Model:   f.Model,
		Format:  clientconfig.FormatYAML,
	}); emitErr == nil {
		fmt.Fprintf(w, "\n# Client config (from another computer, use the address of this one):\n%s", hint)
	}
	if !f.Watch {
		return nil
	}
	return watchRouter(cmd, f, r, router.Servers)
}

// printRouterNotes warns about the servers that do not answer, and says what
// the router does not know of the servers.
func printRouterNotes(cmd *cobra.Command, f *llmRouterFlags, r *recipe.Recipe, servers []llmexport.StandaloneServer) {
	w := cmd.ErrOrStderr()
	for _, problem := range checkRouterServers(cmd.Context(), servers, r.API.Health.Path) {
		if problem != "" {
			fmt.Fprintln(w, problem)
		}
	}
	switch {
	case f.Watch:
		// kdeps sees a server that stops, with or without its metrics.
	case !llmexport.RouterReadsMetrics(r):
		fmt.Fprintln(w, notices.Text("llm.router.no_metrics", "engine", r.ID))
	default:
		for _, problem := range checkRouterMetrics(cmd.Context(), servers) {
			if problem != "" {
				fmt.Fprintln(w, problem)
			}
		}
	}
}

// watchRouter keeps the list of the router right until a person stops kdeps.
func watchRouter(cmd *cobra.Command, f *llmRouterFlags, r *recipe.Recipe, servers []llmexport.StandaloneServer) error {
	w := cmd.ErrOrStderr()
	fmt.Fprintln(w, notices.Text("llm.router.watch", "every", f.Every.String()))
	watch := &routerWatch{
		recipe: r, servers: servers, out: w,
		path:  filepath.Join(f.Output, filepath.FromSlash(llmexport.StandaloneEndpointsFile)),
		fails: make([]int, len(servers)),
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return watch.run(ctx, f.Every)
}

// routerWatch keeps the servers that stopped out of the list of the router.
type routerWatch struct {
	recipe  *recipe.Recipe
	servers []llmexport.StandaloneServer
	// path is the list that the router reads.
	path string
	out  io.Writer
	// fails counts, for each server, the checks in a row with no answer.
	fails []int
}

// run checks the servers until ctx ends, which is how a person stops it.
func (w *routerWatch) run(ctx context.Context, every time.Duration) error {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if err := w.check(ctx); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// check asks each server once and writes the list again when it changed. A
// server leaves the list after llmRouterWatchFails checks with no answer, so
// one slow answer does not take it out. It comes back with its first answer.
func (w *routerWatch) check(ctx context.Context) error {
	down := checkRouterServers(ctx, w.servers, w.recipe.API.Health.Path)
	select {
	case <-ctx.Done():
		// The person stopped the watch: the checks that it cut short say nothing.
		return nil
	default:
	}
	var turned []int
	in := make([]llmexport.StandaloneServer, 0, len(w.servers))
	for i, s := range w.servers {
		was := w.fails[i] >= llmRouterWatchFails
		if down[i] == "" {
			w.fails[i] = 0
		} else if w.fails[i] < llmRouterWatchFails {
			w.fails[i]++
		}
		out := w.fails[i] >= llmRouterWatchFails
		if !out {
			in = append(in, s)
		}
		if out != was {
			turned = append(turned, i)
		}
	}
	for _, i := range turned {
		key := "llm.router.watch.back"
		if w.fails[i] >= llmRouterWatchFails {
			key = "llm.router.watch.out"
		}
		fmt.Fprintln(w.out, notices.Text(key, "server", w.servers[i].HostPort(),
			"time", time.Now().Format(time.TimeOnly), "left", strconv.Itoa(len(in))))
	}
	if len(turned) == 0 {
		return nil
	}
	list, err := llmexport.StandaloneEndpoints(in, w.recipe)
	if err != nil {
		return err
	}
	return writeRouterFiles(filepath.Dir(w.path), map[string]string{filepath.Base(w.path): list})
}

// writeRouterFiles writes the files below dir. Each file gets its new
// content in one step, because a running router reads the server list when
// it changes. The containers run as another user, so all users can read them.
func writeRouterFiles(dir string, files map[string]string) error {
	const (
		dirMode  = 0o755
		fileMode = 0o644
	)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
			return err
		}
		if old, err := os.ReadFile(path); err == nil && string(old) == files[name] {
			continue
		}
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, []byte(files[name]), fileMode); err != nil {
			return err
		}
		if err := filelock.Rename(tmp, path); err != nil {
			return err
		}
	}
	return nil
}

// askRouterServers gets path from each model server, all at the same time,
// and returns what say makes of each answer. status is 0 with no answer.
func askRouterServers(
	ctx context.Context, servers []llmexport.StandaloneServer, path string,
	say func(s llmexport.StandaloneServer, status int) string,
) []string {
	client := &http.Client{Timeout: llmRouterCheckTimeout}
	out := make([]string, len(servers))
	var wg sync.WaitGroup
	for i, s := range servers {
		wg.Go(func() {
			status := 0
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+s.HostPort()+path, nil)
			if err == nil {
				if resp, doErr := client.Do(req); doErr == nil {
					_ = resp.Body.Close()
					status = resp.StatusCode
				}
			}
			out[i] = say(s, status)
		})
	}
	wg.Wait()
	return out
}

// checkRouterServers asks each model server for its health page. It returns,
// for each server, a warning when it gives no good answer, and "" when it does.
func checkRouterServers(ctx context.Context, servers []llmexport.StandaloneServer, healthPath string) []string {
	return askRouterServers(ctx, servers, healthPath, func(s llmexport.StandaloneServer, status int) string {
		switch {
		case status == 0:
			return notices.Text("llm.router.no_answer", "server", s.HostPort())
		case status >= http.StatusInternalServerError:
			return notices.Text("llm.router.not_ready", "server", s.HostPort(), "status", strconv.Itoa(status))
		}
		return ""
	})
}

// checkRouterMetrics asks each model server for the page that the router
// reads its load from. It returns a warning for each server that answers and
// does not give the page: the router then cannot see when that server stops.
func checkRouterMetrics(ctx context.Context, servers []llmexport.StandaloneServer) []string {
	return askRouterServers(ctx, servers, "/metrics", func(s llmexport.StandaloneServer, status int) string {
		if status == 0 || status == http.StatusOK {
			return ""
		}
		return notices.Text("llm.router.no_load", "server", s.HostPort(), "status", strconv.Itoa(status))
	})
}

// startRouter starts the router and the proxy, or starts again the one whose
// configuration changed.
func startRouter(cmd *cobra.Command, compose string) error {
	c := exec.CommandContext(cmd.Context(), "docker", "compose", "-f", compose, "up", "-d")
	c.Stdout, c.Stderr = cmd.ErrOrStderr(), cmd.ErrOrStderr()
	if err := c.Run(); err != nil {
		return fmt.Errorf("docker compose up: %w", err)
	}
	return nil
}
