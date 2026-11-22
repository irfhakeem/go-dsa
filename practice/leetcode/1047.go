package leetcode

// Time Complexity: O(n)
// Space Complexity: O(n)
func removeDuplicates(s string) string {
	n := len(s)
	if n == 1 {
		return s
	}

	var stack []byte
	for i := 0; i < n; i++ {
		m := len(stack)

		if m != 0 && stack[m-1] == s[i] {
			stack = stack[:m-1]
		} else {
			stack = append(stack, s[i])
		}
	}

	return string(stack)
}
