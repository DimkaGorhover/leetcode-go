package lc0434

func countSegments(s string) int {
	i := 0
	j := len(s) - 1

	// trim whitespace suffix
	for j >= i && s[j] == ' ' {
		j--
	}

	// trim whitespace prefix
	for i <= j && s[i] == ' ' {
		i++
	}

	// all spaces
	if i > j {
		return 0
	}

	count := 0

	for i <= j {
		found := false
		for i <= j && s[i] == ' ' {
			found = true
			i++
		}
		if found {
			count++
		} else {
			i++
		}
	}

	return count + 1
}
