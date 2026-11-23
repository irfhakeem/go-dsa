package leetcode

// Time Complexity: O(n)
// Space Complexity: O(1)
func repeatedCharacter(s string) byte {
	arr := make([]int, 26)

	for i, _ := range s {
		arr[s[i]-'a']++

		if arr[s[i]-'a'] > 1 {
			return s[i]
		}
	}

	return 'a'
}
