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

package agent

// MINE-09: ApprovalTokens — policy exception tokens for one-time permission overrides.
// Ported from claw-code rust/crates/runtime/src/approval_tokens.rs.
//
// When PermissionEnforcer denies a tool call, the agent can request an
// ApprovalToken from the user (via ask_user). Once granted, the token can be
// consumed for a one-time exception, bypassing the permission mode check for
// that specific tool+action combination.

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ApprovalScope defines what a token covers: a specific policy, action,
// tool name, and optionally a repository+branch.
type ApprovalScope struct {
	ToolName   string // the tool the token permits (e.g. "bash_exec")
	Action     string // the specific action (e.g. "rm -rf /tmp/cache")
	Repository string // optional repo scope (e.g. "github.com/kdeps/kdeps")
	Branch     string // optional branch scope (e.g. "feature/foo")
}

// String returns a human-readable description of the scope.
func (s ApprovalScope) String() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("tool=%q", s.ToolName))
	if s.Action != "" {
		parts = append(parts, fmt.Sprintf("action=%q", s.Action))
	}
	if s.Repository != "" {
		parts = append(parts, fmt.Sprintf("repo=%q", s.Repository))
	}
	if s.Branch != "" {
		parts = append(parts, fmt.Sprintf("branch=%q", s.Branch))
	}
	return strings.Join(parts, " ")
}

// Matches reports whether the scope covers the given tool name and action.
// Empty fields in the scope are treated as wildcards.
func (s ApprovalScope) Matches(toolName, action string) bool {
	if s.ToolName != toolName {
		return false
	}
	if s.Action != "" && s.Action != action {
		return false
	}
	return true
}

// ApprovalTokenStatus represents the lifecycle state of an approval token.
type ApprovalTokenStatus int

const (
	TokenPending  ApprovalTokenStatus = iota // initial state — awaiting user decision
	TokenGranted                             // user approved the exception
	TokenConsumed                            // used for one-time exception
	TokenExpired                             // TTL expired without consumption
	TokenRevoked                             // user revoked after granting
)

func (s ApprovalTokenStatus) String() string {
	switch s {
	case TokenPending:
		return "pending"
	case TokenGranted:
		return "granted"
	case TokenConsumed:
		return "consumed"
	case TokenExpired:
		return "expired"
	case TokenRevoked:
		return "revoked"
	default:
		return "unknown"
	}
}

// ApprovalDelegationHop records one step in the delegation chain.
type ApprovalDelegationHop struct {
	Actor     string // who delegated (e.g. "user", "admin")
	SessionID string // session in which the delegation occurred
	Reason    string // why the delegation was made
}

// ApprovalToken represents a one-time permission exception.
type ApprovalToken struct {
	TokenID         string
	Scope           ApprovalScope
	Status          ApprovalTokenStatus
	CreatedAt       time.Time
	GrantedAt       time.Time
	ExpiresAt       time.Time // zero = never expires
	ConsumedAt      time.Time
	DelegationChain []ApprovalDelegationHop
}

// ApprovalTokenRegistry manages approval tokens in memory.
type ApprovalTokenRegistry struct {
	mu     sync.RWMutex
	tokens map[string]*ApprovalToken
	nextID atomic.Int64
}

// GlobalApprovalTokenRegistry is the singleton approval token registry.
//
//nolint:gochecknoglobals // Intentional singleton — all registries (task, team, cron, approval) follow the same pattern.
var GlobalApprovalTokenRegistry = NewApprovalTokenRegistry()

// NewApprovalTokenRegistry creates a new empty ApprovalTokenRegistry.
func NewApprovalTokenRegistry() *ApprovalTokenRegistry {
	return &ApprovalTokenRegistry{
		tokens: make(map[string]*ApprovalToken),
	}
}

func (r *ApprovalTokenRegistry) generateID() string {
	id := r.nextID.Add(1)
	return fmt.Sprintf("apt-%d", id)
}

// Request creates a new pending approval token for the given scope.
// Returns the token.
func (r *ApprovalTokenRegistry) Request(scope ApprovalScope, ttl time.Duration) *ApprovalToken {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	token := &ApprovalToken{
		TokenID:   r.generateID(),
		Scope:     scope,
		Status:    TokenPending,
		CreatedAt: now,
	}
	if ttl > 0 {
		token.ExpiresAt = now.Add(ttl)
	}
	r.tokens[token.TokenID] = token
	return token
}

// status returns the status of a token under the lock; an unknown token is
// expired.
func (r *ApprovalTokenRegistry) status(tokenID string) ApprovalTokenStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	if t, ok := r.tokens[tokenID]; ok {
		return t.Status
	}
	return TokenExpired
}

// List returns all tokens, newest first.
func (r *ApprovalTokenRegistry) List() []*ApprovalToken {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*ApprovalToken, 0, len(r.tokens))
	for _, t := range r.tokens {
		result = append(result, t)
	}
	return result
}

// Grant sets a pending token to granted, recording the delegation chain.
// Returns false if the token isn't in pending state.
func (r *ApprovalTokenRegistry) Grant(tokenID, actor, sessionID, reason string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	token, ok := r.tokens[tokenID]
	if !ok || token.Status != TokenPending {
		return false
	}
	token.Status = TokenGranted
	token.GrantedAt = time.Now()
	// The life of a token starts again at the grant. The person can answer
	// minutes after the request, and the model then needs time for the call: a
	// local model on a computer with no graphics card needs minutes for one
	// reply. Without this, a token could be dead before it was granted.
	if !token.ExpiresAt.IsZero() {
		token.ExpiresAt = token.GrantedAt.Add(token.ExpiresAt.Sub(token.CreatedAt))
	}
	token.DelegationChain = append(token.DelegationChain, ApprovalDelegationHop{
		Actor:     actor,
		SessionID: sessionID,
		Reason:    reason,
	})
	return true
}

// Consume marks a granted token as consumed, returning false if the token
// cannot be consumed (not granted, expired, or already consumed).
// Expired tokens are updated to TokenExpired and return false.
func (r *ApprovalTokenRegistry) Consume(tokenID string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	token, ok := r.tokens[tokenID]
	if !ok {
		return false
	}
	if token.Status == TokenGranted {
		if !token.ExpiresAt.IsZero() && now.After(token.ExpiresAt) {
			token.Status = TokenExpired
			return false
		}
		token.Status = TokenConsumed
		token.ConsumedAt = now
		return true
	}
	return false
}

// Revoke sets a token to revoked. Works from any status except consumed.
// Returns false if the token doesn't exist or is already consumed.
func (r *ApprovalTokenRegistry) Revoke(tokenID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	token, ok := r.tokens[tokenID]
	if !ok || token.Status == TokenConsumed {
		return false
	}
	token.Status = TokenRevoked
	return true
}

// UseGranted finds a granted token for a call of toolName and uses it. action
// is what the call does (toolAction), args its arguments as JSON: a token with
// an action covers only a call with that action, or with exactly those
// arguments, and only one call. A token with no action, the "allow always" of
// a person at the prompt, stays valid. It returns the token's id, or "".
func (r *ApprovalTokenRegistry) UseGranted(toolName, action, args string, now time.Time) string {
	r.mu.Lock()
	defer r.mu.Unlock()

	var found *ApprovalToken
	for _, token := range r.tokens {
		if token.Status != TokenGranted || (!token.ExpiresAt.IsZero() && now.After(token.ExpiresAt)) {
			continue
		}
		if !token.Scope.Matches(toolName, action) && !token.Scope.Matches(toolName, args) {
			continue
		}
		if token.Scope.Action == "" {
			return token.TokenID // reusable: keep the one-time tokens
		}
		found = token
	}
	if found == nil {
		return ""
	}
	found.Status = TokenConsumed
	found.ConsumedAt = now
	return found.TokenID
}

// FindMatchingGranted returns a granted, non-expired token matching the given
// tool name and action, or nil. Useful for the BeforeToolCall hook to check
// if a denied tool has a pre-granted exception.
func (r *ApprovalTokenRegistry) FindMatchingGranted(toolName, action string, now time.Time) *ApprovalToken {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, token := range r.tokens {
		if token.Status != TokenGranted {
			continue
		}
		if !token.ExpiresAt.IsZero() && now.After(token.ExpiresAt) {
			continue
		}
		if token.Scope.Matches(toolName, action) {
			return token
		}
	}
	return nil
}
