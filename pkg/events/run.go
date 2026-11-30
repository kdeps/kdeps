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

package events

import "context"

type runEmitterKey struct{}

// WithRunEmitter returns ctx with an emitter for one run. The engine sends
// the step events of the run that ctx starts to it, as well as to its own.
func WithRunEmitter(ctx context.Context, em Emitter) context.Context {
	return context.WithValue(ctx, runEmitterKey{}, em)
}

// RunEmitter returns the run emitter of ctx, or nil.
func RunEmitter(ctx context.Context) Emitter {
	if ctx == nil {
		return nil
	}
	em, _ := ctx.Value(runEmitterKey{}).(Emitter)
	return em
}
