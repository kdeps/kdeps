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

package llm

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/githubref"
	"github.com/kdeps/kdeps/v3/pkg/skills"
)

// skillPaths resolves the skills: entries of a chat. A relative path resolves
// against the run's working folder. An entry that is no path there and reads
// as a GitHub ref is downloaded.
func skillPaths(ctx *executor.ExecutionContext, list []string) ([]string, error) {
	paths := make([]string, len(list))
	for i, entry := range list {
		p := entry
		if !filepath.IsAbs(p) && ctx != nil && ctx.FSRoot != "" {
			p = filepath.Join(ctx.FSRoot, p)
		}
		if _, statErr := os.Stat(p); statErr != nil && isGitHubRef(entry) {
			fetched, err := githubref.Path(runContext(ctx), entry)
			if err != nil {
				return nil, fmt.Errorf("chat.tools.skills: %s is no local path: %w", entry, err)
			}
			p = fetched
		}
		paths[i] = p
	}
	return paths, nil
}

// isGitHubRef reports whether a skills: entry can name a GitHub repository.
func isGitHubRef(entry string) bool {
	if filepath.IsAbs(entry) || strings.HasPrefix(entry, ".") {
		return false
	}
	_, err := domain.ParseGitHubRef(entry)
	return err == nil
}

func runContext(ctx *executor.ExecutionContext) context.Context {
	if ctx == nil || ctx.Ctx == nil {
		return context.Background()
	}
	return ctx.Ctx
}

// chatSources resolves the skills: and repo: of a chat to local skill paths and
// the text for the system prompt. A repository with skills adds its folder to
// the paths. One without skills adds its text.
func chatSources(ctx *executor.ExecutionContext, cfg *domain.ChatConfig) ([]string, string, error) {
	paths, err := skillPaths(ctx, cfg.Skills)
	if err != nil {
		return nil, "", err
	}
	var texts []string
	for _, repo := range cfg.Repo {
		dir, pathErr := githubref.Path(runContext(ctx), repo)
		if pathErr != nil {
			return nil, "", fmt.Errorf("chat.repo: %w", pathErr)
		}
		if info, statErr := os.Stat(dir); statErr == nil && info.IsDir() {
			if _, loadErr := skills.Load([]string{dir}); loadErr == nil {
				paths = append(paths, dir)
				continue
			}
		}
		text, textErr := githubref.Text(runContext(ctx), repo)
		if textErr != nil {
			return nil, "", fmt.Errorf("chat.repo: %w", textErr)
		}
		texts = append(texts, fmt.Sprintf("<repository name=%q>\n%s\n</repository>", repo, strings.TrimSpace(text)))
	}
	return paths, strings.Join(texts, "\n\n"), nil
}

// withSkills gives a chat with skills: or repo: agent mode's skill support: the
// skill list joins the system prompt, and a load_skill tool returns a skill in
// full. The text of a repository without skills joins the system prompt too.
func withSkills(
	ctx *executor.ExecutionContext,
	cfg *domain.ChatConfig,
	messages []map[string]any,
	tools []domain.Tool,
) ([]map[string]any, []domain.Tool, error) {
	if len(cfg.Skills) == 0 && len(cfg.Repo) == 0 {
		return messages, tools, nil
	}
	paths, text, err := chatSources(ctx, cfg)
	if err != nil {
		return nil, nil, err
	}
	if text != "" {
		messages = appendSystem(messages, text)
	}
	if len(paths) == 0 {
		return messages, tools, nil
	}
	list, err := skills.Load(paths)
	if err != nil {
		return nil, nil, err
	}
	messages = appendSystem(messages, skills.Prompt(list))
	tool := domain.Tool{
		Name:    skills.ToolName,
		Execute: func(args map[string]any) (string, error) { return skills.Call(list, args) },
	}
	if spec, ok := api.LookupTool(skills.ToolName); ok {
		tool.Description, tool.Parameters = spec.Description, spec.Parameters
	}
	return messages, append(tools, tool), nil
}

// appendSystem adds block to the system message, which it creates when there
// is none.
func appendSystem(messages []map[string]any, block string) []map[string]any {
	if len(messages) > 0 && messages[0][jsonFieldRole] == roleSystem {
		content, _ := messages[0][jsonFieldContent].(string)
		messages[0][jsonFieldContent] = content + "\n\n" + block
		return messages
	}
	return append([]map[string]any{{jsonFieldRole: roleSystem, jsonFieldContent: block}}, messages...)
}
