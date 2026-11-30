package leetcode

func resultArray(nums []int) []int {
	var arr1 []int
	var arr2 []int

	arr1 = append(arr1, nums[0])
	arr2 = append(arr2, nums[1])

	for i := 2; i < len(nums); i++ {
		if arr1[len(arr1)-1] > arr2[len(arr2)-1] {
			arr1 = append(arr1, nums[i])
			continue
		}

		arr2 = append(arr2, nums[i])
	}

	ans := append(arr1, arr2...)

	return ans
}
