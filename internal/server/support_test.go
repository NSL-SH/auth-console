package server

import "testing"

func TestSupportEnsure(t *testing.T) {
	cases := []struct {
		raw, enabled string
		want         bool
	}{
		// The template's answer wins, whatever the raw flag says.
		{"", "false", false}, // opt-in template, flag absent
		{"", "true", true},   // opt-out template, flag absent
		{"true", "false", false},
		{"false", "true", true},
		// No answer (template predates feature-support-key.sh): old opt-out rule.
		{"", "", true},
		{"true", "", true},
		{"FALSE", "", false},
		{" off ", "", false},
		{"0", "", false},
		{"no", "", false},
		// A garbled answer is no answer.
		{"0", "maybe", false},
		{"", "maybe", true},
	}
	for _, c := range cases {
		if got := supportEnsure(c.raw, c.enabled); got != c.want {
			t.Errorf("supportEnsure(%q, %q) = %v, want %v", c.raw, c.enabled, got, c.want)
		}
	}
}
