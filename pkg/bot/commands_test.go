package bot

import (
	"regexp"
	"testing"
)

// The version command must match "version" and nothing broader, and must be
// checked before the loosely anchored insult/thanks patterns.
func TestVersionCommandPattern(t *testing.T) {
	re := regexp.MustCompile(globalRegexOptions + `^version\??$`)
	for _, in := range []string{"version", "Version", "VERSION?"} {
		if !re.MatchString(in) {
			t.Errorf("expected %q to match", in)
		}
	}
	for _, in := range []string{"versions", "what version", "version please", "v"} {
		if re.MatchString(in) {
			t.Errorf("expected %q not to match", in)
		}
	}
}
