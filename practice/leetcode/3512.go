package leetcode

// Time Complexity: O(n)
// Space Complexity: O(1)
func minOperations(nums []int, k int) int {
	sum := 0
	for _, num := range nums {
		sum += num
	}

	return sum % k
}
