package leetcode

import "strings"

// Time Complexity: O(n)
// Space Complexity: O(n)
func reverseByType(s string) string {
	var special []byte
	var letter []byte

	for i, _ := range s {
		if s[i] >= 'a' && s[i] <= 'z' {
			letter = append(letter, s[i])
		} else {
			special = append(special, s[i])
		}
	}

	var b strings.Builder
	si := len(special) - 1
	li := len(letter) - 1

	for i, _ := range s {
		if s[i] >= 'a' && s[i] <= 'z' {
			b.WriteByte(letter[li])
			li--
		} else {
			b.WriteByte(special[si])
			si--
		}
	}

	return b.String()
}
