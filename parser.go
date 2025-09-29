package main

import (
	"strings"
)

const separator = "<$>"

// splitKeepDelimiters разбивает строку по разделителю и сохраняет разделитель как часть результирующих строк.
func splitKeepDelimiters(s string, delims ...string) []string {
	for _, delim := range delims {
		s = strings.ReplaceAll(s, delim, separator+delim)
	}
	split := strings.Split(s, separator)
	for i, s1 := range split {
		split[i] = strings.TrimSpace(s1)
	}
	return split
}
