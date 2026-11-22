package leetcode

// Time Complexity: O(n)
// Space Complexity: O(1)
func numberOfSubstrings(s string) int {
	count := 0
	lastIdx := [3]int{-1, -1, -1}

	for i := 0; i < len(s); i++ {
		lastIdx[s[i]-'a'] = i

		mn := min(lastIdx[0], lastIdx[1], lastIdx[2])
		if mn != -1 {
			count += mn + 1
		}
	}

	return count
}
