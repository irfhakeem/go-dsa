package leetcode

// Time Complexity: O(n)
// Space Complexity: O(1)
func minimizedStringLength(s string) int {
	mp := make([]bool, 26)
	count := 0
	for i, _ := range s {
		if !mp[s[i]-'a'] {
			mp[s[i]-'a'] = true
			count++
		}
	}

	return count
}
