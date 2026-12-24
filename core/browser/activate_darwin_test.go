//go:build darwin

package browser

import "testing"

func TestAppleScriptString(t *testing.T) {
	cases := []struct{ in, want string }{
		{"plain title", `"plain title"`},
		{`say "hi"`, `"say \"hi\""`},
		{`back\slash`, `"back\\slash"`},
		{"line\nbreak\ttab", `"line break tab"`},
		{`" & (do shell script "x") & "`, `"\" & (do shell script \"x\") & \""`},
	}
	for _, c := range cases {
		if got := appleScriptString(c.in); got != c.want {
			t.Errorf("appleScriptString(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
