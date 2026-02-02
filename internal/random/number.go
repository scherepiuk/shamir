package random

import (
	"crypto/rand"
	"math/big"
)

func Number(max int64) int {
	m := big.NewInt(max)
	x, _ := rand.Int(rand.Reader, m) // NOTE: Ignoring error.
	return int(x.Int64())
}

func Numbers(size int, max int64) []int {
	numbers := make([]int, size)
	for i := range size {
		numbers[i] = Number(max)
	}
	return numbers
}
