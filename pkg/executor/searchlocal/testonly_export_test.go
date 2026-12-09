package searchlocal

import "github.com/kdeps/kdeps/v3/pkg/knowledge"

// isIndexableExt returns true if a file is indexed (search.yaml's extensions,
// never a secret). Without the rules nothing is.
func isIndexableExt(name string) bool {
	f, err := knowledge.SearchFilter()
	return err == nil && f.Indexable(name)
}
