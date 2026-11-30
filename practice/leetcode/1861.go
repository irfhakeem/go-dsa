package leetcode

// Time Complexity: O(n^2)
// Space Complexity: O(n)
func rotateTheBox(boxGrid [][]byte) [][]byte {
	for i := 0; i < len(boxGrid); i++ {
		empty := len(boxGrid[i]) - 1
		for j := len(boxGrid[i]) - 1; j >= 0; j-- {
			if boxGrid[i][j] == '*' {
				empty = j - 1
			} else if boxGrid[i][j] == '#' {
				boxGrid[i][j], boxGrid[i][empty] = boxGrid[i][empty], boxGrid[i][j]
				empty--
			}
		}
	}

	var ans [][]byte
	for i := 0; i < len(boxGrid[0]); i++ {
		var tmp []byte
		for j := len(boxGrid) - 1; j >= 0; j-- {
			tmp = append(tmp, boxGrid[j][i])
		}

		ans = append(ans, tmp)
	}

	return ans
}
