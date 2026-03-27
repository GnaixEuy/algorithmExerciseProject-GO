package 题目

// 88. 合并两个有序数组
func merge(nums1 []int, m int, nums2 []int, n int) {
	tmpNums := make([]int, m+n)
	i, j, k := 0, 0, 0
	copy(tmpNums, nums1)
	for i < m && j < n {
		if tmpNums[i] <= nums2[j] {
			nums1[k] = tmpNums[i]
			i++
		} else {
			nums1[k] = nums2[j]
			j++
		}
		k++
	}
	if i < m {
		copy(nums1[k:], tmpNums[i:m])
	}
	if j < n {
		copy(nums1[k:], nums2[j:n])
	}
}

func main() {
	// 测试用例
	nums1 := []int{1, 2, 3, 0, 0, 0}
	m := 3
	nums2 := []int{2, 5, 6}
	n := 3
	merge(nums1, m, nums2, n)

	// 输出结果
	for _, num := range nums1 {
		print(num)
	}

}
