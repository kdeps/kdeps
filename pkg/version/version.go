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

// Package version provides global version information for KDeps.
package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// devVersion is the version of a build that sets none.
const devVersion = "2.0.0-dev"

var (
	// Version is the current version of KDeps.
	//nolint:gochecknoglobals // Version is injected at build time via ldflags
	Version = devVersion
	// Commit is the git commit SHA of the current build.
	//nolint:gochecknoglobals // Commit is injected at build time via ldflags
	Commit = "dev"
)

// releaseRE matches a release or nightly tag, not a commit's pseudo-version.
var releaseRE = regexp.MustCompile(`^v\d+\.\d+\.\d+(-nightly\d+)?$`)

// UseBuildInfo sets Version from what Go recorded in the binary, where the
// build did not set it. main calls it once, before anything reads Version.
func UseBuildInfo() {
	if info, ok := debug.ReadBuildInfo(); ok {
		Version = fromBuildInfo(Version, info)
	}
}

// fromBuildInfo is the version of a kdeps made with
// `go install github.com/kdeps/kdeps/v3@VERSION`: that build passes no
// ldflags, but Go records the module version. Only a module that Go
// downloaded has a sum, so a build in a checkout stays current.
func fromBuildInfo(current string, info *debug.BuildInfo) string {
	if current != devVersion || info.Main.Sum == "" || !releaseRE.MatchString(info.Main.Version) {
		return current
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}

// GoInstalled reports whether this binary comes from `go install`: only a
// module that Go downloaded has a sum.
func GoInstalled() bool {
	info, ok := debug.ReadBuildInfo()
	return ok && info.Main.Sum != ""
}
