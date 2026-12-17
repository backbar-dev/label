package appbrand

import "github.com/backbar-dev/label/tokens"

func contrastHex(a, b string) float64            { return tokens.Ratio(a, b) }
func derive(p []string, lead int) (theme, error) { return deriveWith(p, lead, nil) }

// textPairs lists every text-on-background pair the stylesheet uses, so a
// test can hold each one to 4.5:1.
func textPairs(tokens []token) [][2]string {
	v := map[string]string{}
	for _, t := range tokens {
		v[t.Name] = t.Value
	}
	pairs := [][2]string{
		{"ink", "ground"}, {"ink", "surface"}, {"muted", "ground"}, {"muted", "surface"},
		{"ink", "primary-tint"}, {"muted", "primary-tint"},
		{"success-ink", "success-tint"}, {"warning-ink", "warning-tint"}, {"danger-ink", "danger-tint"},
		{"danger-ink", "surface"}, {"on-danger", "danger"}, {"success-ink", "surface"},
	}
	for _, n := range []string{"primary", "highlight", "accent-1", "accent-2", "accent-3"} {
		pairs = append(pairs, [2]string{"on-" + n, n}, [2]string{"ink", n + "-tint"})
	}
	out := make([][2]string, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, [2]string{v[p[0]], v[p[1]]})
	}
	return out
}
