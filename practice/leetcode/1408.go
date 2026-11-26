package leetcode

import "strings"

// Time Complexity: O(n^2 * m^2)
// Space Complexity: O(m)
func stringMatching(words []string) []string {
	mp := make(map[string]bool)
	for i := 0; i < len(words)-1; i++ {
		for j := i + 1; j < len(words); j++ {
			if len(words[i]) > len(words[j]) {
				if strings.Contains(words[i], words[j]) {
					mp[words[j]] = true
				}
			} else {
				if strings.Contains(words[j], words[i]) {
					mp[words[i]] = true
				}
			}
		}
	}

	ans := make([]string, len(mp))
	i := 0
	for k, _ := range mp {
		ans[i] = k
		i++
	}

	return ans
}
