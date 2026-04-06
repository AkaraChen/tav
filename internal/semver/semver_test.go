package semver

import "testing"

func TestBump(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		version string
		kind    string
		want    string
	}{
		{name: "patch from stable", version: "1.2.3", kind: "patch", want: "1.2.4"},
		{name: "minor from stable", version: "1.2.3", kind: "minor", want: "1.3.0"},
		{name: "major from stable", version: "1.2.3", kind: "major", want: "2.0.0"},
		{name: "alpha from stable", version: "1.2.3", kind: "alpha", want: "1.2.4-alpha.1"},
		{name: "alpha increments", version: "1.2.4-alpha.1", kind: "alpha", want: "1.2.4-alpha.2"},
		{name: "beta from alpha switches label", version: "1.2.4-alpha.2", kind: "beta", want: "1.2.4-beta.1"},
		{name: "patch finalizes prerelease", version: "1.2.4-beta.3", kind: "patch", want: "1.2.4"},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := Bump(test.version, test.kind)
			if err != nil {
				t.Fatalf("Bump() error = %v", err)
			}

			if got != test.want {
				t.Fatalf("Bump() = %s, want %s", got, test.want)
			}
		})
	}
}

func TestParseRejectsInvalidVersion(t *testing.T) {
	t.Parallel()

	if _, err := Parse("v1.2.3"); err == nil {
		t.Fatal("Parse() expected an error for invalid version")
	}
}
