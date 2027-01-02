package lc0504

const base = 7

// sign + 9 digits of 10^7 in base 7
// Calculation: 1 + math.Ceil(base * math.Log(10) / math.Log(base))
const maxResLen = 10

func convertToBase7(num int) string {
	if num == 0 {
		return "0"
	}

	negative := num < 0
	if negative {
		num = -num
	}

	res := [maxResLen]byte{}
	i := len(res)

	for num > 0 {
		i--
		res[i] = byte((num % base) + '0')
		num /= base
	}

	if negative {
		i--
		res[i] = '-'
	}

	return string(res[i:])
}
