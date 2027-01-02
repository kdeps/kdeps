package api

import "testing"

// Token is the bearer token for this process. It is not logged.
func (s *Server) Token() string { return s.token }

// ComponentOutputFields is componentOutputFields for the tests of package api_test.
func ComponentOutputFields(t *testing.T, component string) []string {
	t.Helper()
	return componentOutputFields(t, component)
}
