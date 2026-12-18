func hasDuplicate(nums []int) bool {
	seq := make(map[int]int)

	for _, n := range nums {
		if v := seq[n]; v != 0 {
			return true 
		}

		seq[n] = 1
	}

	return false 
}
