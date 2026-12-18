func isAnagram(s string, t string) bool {
	m := make(map[rune]int)

	for _, c := range s {
		if v := m[c]; v == 0 {
			m[c] = 1
			continue
		}

		m[c]++
	}

	for _, c := range t {
		if v := m[c]; v == 0 {
			return false	
		}

		m[c]--
	}

	for _, v := range m {
		if v != 0 {
			return false
		}
	}

	return true
}
