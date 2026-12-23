package p1047

func removeDuplicates(s string) string {
	if s == "" {
		return s
	}

	stack := make([]uint8, len(s))
	size := 0
	removed := false

	for i := 0; i < len(s); i++ {
		c := s[i]
		removed = false
		for size > 0 && stack[size-1] == c {
			removed = true
			size--
		}
		if !removed {
			stack[size] = c
			size++
		}
	}

	return string(stack[:size])
}
