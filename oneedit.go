// Package oneedit determines whether two strings are exactly one edit apart.
package oneedit

// OneEdit reports whether a and b can be made equal by exactly one character
// addition, modification or removal applied to either string.
func OneEdit(a, b string) bool {
	if len(a) < len(b) {
		a, b = b, a
	}

	if len(a)-len(b) > 1 {
		return false
	}

	sameLength := len(a) == len(b)
	differences := 0
	i, j := 0, 0
	for j < len(b) {
		if a[i] != b[j] {
			differences++
			if differences > 1 {
				return false
			}

			if !sameLength {
				i++
				continue
			}
		}
		i++
		j++
	}

	// `b` matches start of `a`, but `a` has another char. (eg, a = "cat", b = "ca")
	if i < len(a) {
		differences++
	}

	return differences == 1
}
