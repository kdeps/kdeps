package api

// Token is the bearer token for this process. It is not logged.
func (s *Server) Token() string { return s.token }
