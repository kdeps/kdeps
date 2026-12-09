package verify

import (
	"errors"
	"strings"
)

// Error returns a formatted error listing all findings, or nil if none.
func (r Result) Error() error {
	if len(r.Findings) == 0 {
		return nil
	}
	var sb strings.Builder
	sb.WriteString("pre-publish verification failed:\n")
	for _, f := range r.Findings {
		sb.WriteString("  " + f.String() + "\n")
	}
	return errors.New(sb.String())
}
