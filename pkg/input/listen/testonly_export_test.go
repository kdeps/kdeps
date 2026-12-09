package listen

import "net"

func (h *webhookHub) boundAddr(addr string) net.Addr {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.addrs[addr]
}
