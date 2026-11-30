package leetcode

import (
	"cmp"
	"slices"
)

// Time Complexity: O(n log n)
// Space Complexity: O(1)
func findGCD(nums []int) int {
	slices.SortFunc(nums, func(a, b int) int {
		return cmp.Compare(a, b)
	})

	for i := nums[0]; i >= 1; i-- {
		if nums[0]%i == 0 && nums[len(nums)-1]%i == 0 {
			return i
		}
	}

	return 1
}
