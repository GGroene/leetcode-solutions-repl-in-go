package exercises

func Search(nums []int, target int) int {
	l := 0
	n := len(nums) - 1
	for l <= n {
		mid := (n + l) / 2
		if nums[mid] == target {
			return mid
		}

		if nums[l] <= nums[mid] {
			if nums[l] <= target && target <= nums[mid] {
				n = mid - 1
			} else {
				l = mid + 1
			}
		} else {
			if nums[mid] < target && target <= nums[n] {
				l = mid + 1
			} else {
				n = mid - 1
			}
		}
	}
	return -1
}
