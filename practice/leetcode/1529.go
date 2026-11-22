package leetcode

// Time Complexity: O(n)
// Space Complexity: O(1)
func minFlips(target string) int {
	count := 0
	if target[0] == '1' {
		count++
	}

	for i := 1; i < len(target); i++ {
		if target[i] != target[i-1] {
			count++
		}
	}

	return count
}
