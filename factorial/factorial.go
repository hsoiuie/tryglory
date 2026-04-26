package factorial

import (
	"errors"
)

// Factorial calculates the factorial of a non-negative integer n.
// It returns an error if n is negative.
func Factorial(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("factorial is not defined for negative numbers")
	}
	if n == 0 || n == 1 {
		return 1, nil
	}
	result := int(1)
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result, nil
}