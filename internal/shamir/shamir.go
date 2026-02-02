package shamir

import (
	"math"

	"github.com/scherepiuk/shamir/internal/random"
)

const coefficientsMax = 1 << 14

type share = [2]int

func Encrypt(secret, n, k int) ([]share, []int) {
	if n <= 0 || k <= 0 {
		panic("n and k must be > 0")
	}
	if n < k {
		panic("n must be >= k")
	}

	numbers := random.Numbers(k-1, coefficientsMax)
	coefficients := append([]int{secret}, numbers...)
	return generateShares(coefficients, n), coefficients
}

func Decrypt(shares []share, k int) int {
	if len(shares) == 0 || k == 0 {
		return 0
	}
	if k > len(shares) {
		k = len(shares)
	}

	// Lagrange interpolation:
	secret := 0.0

	for i := range k {
		xi := float64(shares[i][0])
		yi := float64(shares[i][1])

		li := 1.0
		for j := range k {
			if j == i {
				continue
			}
			xj := float64(shares[j][0])
			li *= -xj / (xi - xj)
		}
		secret += yi * li
	}

	return int(math.Round(secret))
}

func GenerateShare(coefficients []int, x int) share {
	sum := 0
	for j, coef := range coefficients {
		sum += coef * pow(x, j)
	}
	return share{x, sum}
}

func generateShares(coefficients []int, n int) []share {
	shares := make([]share, n)
	for i := range n {
		shares[i] = GenerateShare(coefficients, i+1)
	}
	return shares
}

func pow(a, b int) int {
	return int(math.Pow(float64(a), float64(b)))
}
