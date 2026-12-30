package services

import (
	"reflect"
	"testing"
)

func TestShlex(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"plain words", `git log --oneline`, []string{"git", "log", "--oneline"}},
		{"single quotes are literal", `grep '\d+ "x"'`, []string{"grep", `\d+ "x"`}},
		{"backslash outside quotes", `a\ b \d`, []string{"a b", "d"}},
		{"empty quoted token", `echo ""`, []string{"echo", ""}},

		// Inside double quotes a backslash only escapes $ ` " \ and newline.
		{"double quotes escape specials", `echo "\$ \` + "`" + ` \" \\"`, []string{"echo", "$ ` \" \\"}},
		{"double quotes keep other backslashes", `grep -E "\d+\.\w"`, []string{"grep", "-E", `\d+\.\w`}},
		{"double quotes keep backslash n", `printf "%s\n"`, []string{"printf", `%s\n`}},
		{"double quotes join continued lines", "echo \"a\\\nb\"", []string{"echo", "ab"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Shlex(tt.in)
			if err != nil {
				t.Fatalf("Shlex(%q): %v", tt.in, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Shlex(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestShlexUnterminated(t *testing.T) {
	for _, in := range []string{`'a`, `"a`, `"a\"`, `a\`} {
		if got, err := Shlex(in); err == nil {
			t.Errorf("Shlex(%q) = %q, want an error", in, got)
		}
	}
}
