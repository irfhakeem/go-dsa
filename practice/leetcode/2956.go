package leetcode

// Time Complexity: O(n + m)
// Space Complexity: O(n + m)
func findIntersectionValues(nums1 []int, nums2 []int) []int {
	mp1 := make(map[int]int)
	for _, num := range nums1 {
		mp1[num]++
	}

	mp2 := make(map[int]int)
	for _, num := range nums2 {
		mp2[num]++
	}

	ans := make([]int, 2)
	for num, _ := range mp2 {
		_, ok := mp1[num]

		if ok {
			ans[0] += mp1[num]
		}
	}

	for num, _ := range mp1 {
		_, ok := mp2[num]

		if ok {
			ans[1] += mp2[num]
		}
	}

	return ans
}
