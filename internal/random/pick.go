package random

import "math/rand"

func Pick[T any](s []T, n int) []T {
	if n <= 0 {
		return []T{}
	}

	if n >= len(s) {
		return append([]T(nil), s...)
	}

	result := append([]T(nil), s...)

	// Fisher-Yates shuffle up to n elements.
	for i := range n {
		j := rand.Intn(len(s)-i) + i
		result[i], result[j] = result[j], result[i]
	}

	return result[:n]
}
