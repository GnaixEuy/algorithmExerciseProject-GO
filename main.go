package main

func main() {
	// 测试用例
	removeDuplicates([]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4})

}
func removeDuplicates(nums []int) int {
	left := 0
	for i := 1; i < len(nums); i++ {
		if nums[i] == nums[i-1] {
			nums[left] = nums[i]
			left++
		}
	}
	return left
}
