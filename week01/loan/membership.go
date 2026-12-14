package loan

import "fmt"

const MaxMonths = 12
const MinMonths = 1

func ValidateMembership(months int) (bool, string) {
	if months < 0 {
		return false, "membership cannot be negative"
	}

	if months < MinMonths {
		return false, fmt.Sprintf("membership must be at least %d months", MinMonths)
	}

	if months > MaxMonths {
		return false, fmt.Sprintf("maximum membership is %d months", MaxMonths)
	}

	return true, "ok"
}
