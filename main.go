package main

import (
	"fmt"

	"github.com/scherepiuk/shamir/internal/random"
	"github.com/scherepiuk/shamir/internal/shamir"
)

const (
	s = 1234
	n = 5
	k = 3
)

func main() {
	shares, _ := shamir.Encrypt(s, n, k)
	secret := shamir.Decrypt(random.Pick(shares, k), k)
	fmt.Println(secret)
}
