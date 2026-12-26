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
var _ = func() bool {
	haveTool = func(string) error { return nil }
	return true
}()

func textLogger(w io.Writer) *slog.Logger { return slog.New(slog.NewTextHandler(w, nil)) }
