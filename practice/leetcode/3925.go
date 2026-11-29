package leetcode

// Time Complexity: O(n)
// Space Complexity: O(n)
func concatWithReverse(nums []int) []int {
	for i := len(nums) - 1; i >= 0; i-- {
		nums = append(nums, nums[i])
	}

	return nums
}
