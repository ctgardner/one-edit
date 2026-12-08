package oneedit

import "testing"

type testCase struct {
	name string
	a, b string
	want bool
}

var testCases = []testCase{
	{"identical", "cat", "cat", false},
	{"modify middle", "cat", "cut", true},
	{"remove middle", "cat", "ct", true},
	{"remove last", "cat", "ca", true},
	{"remove first", "cat", "at", true},

	// Empty strings.
	{"both empty", "", "", false},
	{"empty and one char", "", "a", true},

	// More than one edit.
	{"two modifications", "cat", "cog", false},
	{"lengths differ by two", "cat", "c", false},
	// Lengths differ by one, but the strings differ elsewhere too. Same
	// characters plus one extra, so counting characters isn't enough.
	{"remove and reorder", "aab", "ba", false},

	// Case-sensitive.
	{"case change", "cat", "Cat", true},

	// Whitespace is a character like any other.
	{"add trailing space", "cat", "cat ", true},
}

func TestOneEdit(t *testing.T) {
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := OneEdit(tc.a, tc.b); got != tc.want {
				t.Errorf("OneEdit(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// The problem is symmetric: an addition to one string is a removal from the
// other, and a modification works either way. So swapping the arguments must
// never change the answer.
func TestOneEditSymmetric(t *testing.T) {
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := OneEdit(tc.b, tc.a); got != tc.want {
				t.Errorf("OneEdit(%q, %q) = %v, want %v", tc.b, tc.a, got, tc.want)
			}
		})
	}
}
