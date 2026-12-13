package tw

import "strings"

// Mix joins Tailwind-style class strings into one string.
// Useful for reusing/composing class fragments while keeping editor autocomplete.
func Mix(classes ...string) string {
	return strings.Join(classes, " ")
}

// M is short for Mix.
func M(classes ...string) string { return Mix(classes...) }
