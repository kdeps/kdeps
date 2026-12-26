package listen

import (
	"io"
	"log/slog"
	"net"
)

func (h *webhookHub) boundAddr(addr string) net.Addr {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.addrs[addr]
}

// The tools of the tests are no tools of kdeps.
//
//nolint:gochecknoinits // one switch for every test of the package
func init() { haveTool = func(string) error { return nil } }

func textLogger(w io.Writer) *slog.Logger { return slog.New(slog.NewTextHandler(w, nil)) }
