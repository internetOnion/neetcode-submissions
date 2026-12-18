func twoSum(nums []int, target int) []int {
	m := make(map[int]int)

	for j, num := range nums {
		left := target - num
		if i, found := m[left]; found {
			return []int{i, j}
		}
		m[num] = j
	}

	return []int{}
}