package leetcode

import "slices"

// Time Complexity: O(n)
// Space Complexity: O(n)
func findMatrix(nums []int) [][]int {
	var ans [][]int

	for len(nums) > 0 {
		mp := make(map[int]bool)
		i := 0
		var tmp []int

		for i < len(nums) {
			_, ok := mp[nums[i]]
			if !ok {
				mp[nums[i]] = true
				tmp = append(tmp, nums[i])
				nums = slices.Delete(nums, i, i+1)
			} else {
				i++
			}
		}

		if len(tmp) > 0 {
			ans = append(ans, tmp)
		}
	}

	return ans
}
