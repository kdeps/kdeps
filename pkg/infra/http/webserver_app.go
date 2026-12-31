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

package http

import (
	"context"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// StartAppCommand runs the command of an app route until it ends.
func (s *WebServer) StartAppCommand(ctx context.Context, route *domain.WebRoute) {
	debugEnter("StartAppCommand")
	if route.Command == "" {
		return
	}
	s.runAppCommand(ctx, route, s.newApp(route))
}

func (s *WebServer) runAppCommand(ctx context.Context, route *domain.WebRoute, app *appProcess) {
	defer close(app.done)

	workDir := appRouteWorkDir(s, route)
	s.logBackgroundInfo(ctx, "starting app command", "command", route.Command, "workDir", workDir)
	if route.AppPort > 0 && portTaken(ctx, route.AppPort) {
		s.logBackgroundError(ctx, "another program already uses the appPort: the route shows that program",
			"path", route.Path, "appPort", route.AppPort)
	}

	cmd := newAppShellCommand(ctx, workDir, route.Command)
	app.err = s.startAppCommand(app, cmd)
	if app.stopping.Load() && app.cmd == nil {
		return
	}
	if app.err != nil {
		s.logBackgroundError(ctx, "failed to start app command", "command", route.Command, "error", app.err)
		return
	}
	s.logBackgroundInfo(ctx, "app command started", "command", route.Command, "pid", cmd.Process.Pid)

	app.err = cmd.Wait()
	if app.stopping.Load() || ctx.Err() != nil {
		s.logBackgroundInfo(ctx, "app command stopped", "command", route.Command)
		return
	}
	logAppCommandExit(ctx, s, route.Command, app.err)
}

// Stop stops the web server and cleans up running commands.
func (s *WebServer) Stop(ctx context.Context) {
	debugEnter("Stop")
	s.logger.DebugContext(ctx, "stopping web server and cleaning up commands")
	s.stopApps(ctx)
}
