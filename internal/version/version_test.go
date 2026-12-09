package version

import "testing"

// HXT-1.1: the server treats an agent version that differs from its own only
// by a leading "v" or by surrounding spaces as the same version.
func TestSame(t *testing.T) {
	cases := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{"HXT-1.1 leading v is the same version", "v1.2.3", "1.2.3", true},
		{"HXT-1.1 leading V is the same version", "V1.2.3", "1.2.3", true},
		{"HXT-1.1 surrounding spaces are the same version", " 1.2.3 ", "1.2.3", true},
		{"HXT-1.1 leading v and surrounding spaces are the same version", " v1.2.3 ", "1.2.3", true},
		{"HXT-1.1 identical versions match", "1.2.3", "1.2.3", true},
		{"HXT-1.1 a real mismatch does not match", "1.2.4", "1.2.3", false},
		{"HXT-1.1 only one leading v is ignored", "vv1.2.3", "1.2.3", false},
		{"HXT-1.1 an inner space is not ignored", "1.2. 3", "1.2.3", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Same(tc.a, tc.b); got != tc.want {
				t.Fatalf("Same(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
