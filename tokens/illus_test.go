package tokens

import (
	"strings"
	"testing"
)

func illusTheme() Theme {
	return Derive(Seeds{
		Colours: [5]string{"#0b1220", "#f2d14b", "#4fd1e8", "#5be08a", "#ff7a6b"},
		Neutral: "#2c3c5a", NeutralChroma: 0.008, Signals: true,
	})
}

// The illustration roles keep their floors in both modes and the dark
// treatment, and a line as bright as the text is reported.
func TestIllustrationRolesAndPlantedFault(t *testing.T) {
	th := illusTheme()
	for _, r := range IllustrationResults(th) {
		if !r.OK() {
			t.Error(r)
		}
	}
	for _, p := range IllustrationRules(th) {
		t.Error(p)
	}
	ill := Illustration(th)
	if len(ill.Light.Names) != len(IllusNames) || len(ill.Dark.Names) != len(IllusNames) {
		t.Fatalf("the roles are %v and %v, want %v", ill.Light.Names, ill.Dark.Names, IllusNames)
	}
	// Plant the fault: a dark theme whose text colour is already as soft as the
	// drawing line, so that the line is not measurably dimmer.
	bad := illusTheme()
	bad.Dark.Values["ink"] = ill.Dark.Get("illus-ink")
	if got := strings.Join(IllustrationRules(bad), "\n"); !strings.Contains(got, "illus-ink") {
		t.Errorf("a line no dimmer than the text was not reported: %q", got)
	}
}
