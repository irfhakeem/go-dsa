package leetcode

// Time Complexity: O(n)
// Space Complexity: O(1)
func abs(a, b int) int {
	if a-b > 0 {
		return a - b
	}
	return b - a
}

func elevatorRequests(n int, requests []int) int {
	time := requests[0]
	for i := 1; i < len(requests); i++ {
		time += abs(requests[i-1], requests[i])
	}

	return time
}
