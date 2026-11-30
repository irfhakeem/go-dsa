package leetcode

// Time Complexity: O(n)
// Space Complexity: O(1)
func diagonalSum(mat [][]int) int {
	n := len(mat)
	if n == 1 {
		return mat[0][0]
	}

	sum := 0
	l, r := 0, n-1

	for l <= r {
		if l == r {
			sum += mat[l][l]
		} else {
			sum += mat[l][l] + mat[l][r] + mat[r][l] + mat[r][r]
		}

		l++
		r--
	}

	return sum
}
