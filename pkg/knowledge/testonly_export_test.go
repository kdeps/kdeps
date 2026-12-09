package knowledge

import kgknowledge "github.com/kdeps/kartographer/knowledge"

// inferred adds a model-found edge unless the same relation is already
// extracted; a later, more confident guess replaces an earlier one and keeps
// that guess's source evidence.
func (b *builder) inferred(from, to, rel string, conf float64, file, loc string) {
	b.kg.Infer(from, to, rel, conf, policy().AmbiguousBelow, file, loc)
}

// parseFound reads a model's reply with kartographer, by extract.yaml's rules.
func parseFound(reply string, r extractRules) (kgknowledge.Found, error) {
	return kgknowledge.ParseFound(reply, r.parseOptions())
}
