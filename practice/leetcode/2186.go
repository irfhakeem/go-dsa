package leetcode

// Time Complexity: O(n)
// Space Complexity: O(n)
func minSteps(s string, t string) int {
	mpS := make(map[byte]int)
	mpT := make(map[byte]int)

	for i, _ := range s {
		mpS[s[i]]++
	}

	for i, _ := range t {
		mpT[t[i]]++
	}

	countIdentic := 0
	for k, _ := range mpS {
		_, ok := mpT[k]

		if ok {
			countIdentic += min(mpT[k], mpS[k])
		}
	}

	return len(s) - countIdentic + len(t) - countIdentic
}
