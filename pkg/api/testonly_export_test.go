package api

// Addr is the host:port the listener bound.
func (s *Server) Addr() string { return s.addr }

// Token is the bearer token for this process. It is not logged.
func (s *Server) Token() string { return s.token }
