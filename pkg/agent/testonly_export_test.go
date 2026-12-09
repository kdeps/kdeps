package agent

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// Get returns a token by ID, or nil if not found.
func (r *ApprovalTokenRegistry) Get(tokenID string) *ApprovalToken {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.tokens[tokenID]
}

// LastAutoRoster returns the most recent auto-generated judge panel, or nil.
func (l *Loop) LastAutoRoster() []domain.Judge {
	if l == nil {
		return nil
	}
	return l.lastAutoRoster
}

// clearModelRecord deletes a model's record and reports whether it had one.
func clearModelRecord(backend, model string) bool {
	modelRecordsMu.Lock()
	defer modelRecordsMu.Unlock()
	recs := readModelRecords()
	key := modelRecordKey(backend, model)
	if _, ok := recs[key]; !ok {
		return false
	}
	delete(recs, key)
	writeModelRecords(recs)
	return true
}

// SetEventEnabled persists an event's enabled/disabled state to
// ~/.kdeps/events/<name>.yaml and reloads the in-process registry immediately, so
// the change takes effect without a restart. Errors if name isn't a
// registered event -- there's nothing to toggle otherwise.
func SetEventEnabled(name string, enabled bool) error {
	e, ok := EventByName(name)
	if !ok {
		return fmt.Errorf("events: unknown event %q", name)
	}
	e.Disabled = !enabled
	if err := writeUserEvents([]Event{e}); err != nil {
		return err
	}
	initEvents()
	return nil
}

// writeUserEvents writes one ~/.kdeps/events/<name>.yaml per event,
// overriding any built-in or existing user event of the same name (see
// mergeUserEvents).
func writeUserEvents(entries []Event) error {
	return writeUserYAMLDir(entries, userEventsDir, func(e Event) string { return e.Name }, "event")
}

// writeUserYAMLDir writes one <dirFn()>/<name>.yaml per entry, overriding
// any built-in or existing user entry of the same name. Shared by
// writeUserEvents.
func writeUserYAMLDir[T any](entries []T, dirFn func() (string, error), nameOf func(T) string, kind string) error {
	if len(entries) == 0 {
		return nil
	}
	dir, err := dirFn()
	if err != nil {
		return fmt.Errorf("write %s overrides: %w", kind, err)
	}
	if mkErr := AppFS.MkdirAll(dir, 0o750); mkErr != nil {
		return fmt.Errorf("write %s overrides: create %s: %w", kind, dir, mkErr)
	}
	for _, e := range entries {
		data, marshalErr := yaml.Marshal(e)
		if marshalErr != nil {
			return fmt.Errorf("write %s overrides: marshal %q: %w", kind, nameOf(e), marshalErr)
		}
		p := filepath.Join(dir, sanitizeAssetName(nameOf(e))+".yaml")
		if writeErr := afero.WriteFile(AppFS, p, data, 0o600); writeErr != nil {
			return fmt.Errorf("write %s overrides: write %s: %w", kind, p, writeErr)
		}
	}
	return nil
}

// sanitizeAssetName reduces name to a single safe path component --
// stripping any directory traversal or separator an untrusted name
// might carry -- before it is used as a filename or directory name.
func sanitizeAssetName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = filepath.Base(name)
	if name == "" || name == "." || name == ".." {
		return "unnamed"
	}
	return name
}
