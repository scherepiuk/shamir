package shamir

import (
	"testing"

	"github.com/scherepiuk/shamir/internal/random"
)

func TestEncryptDecryptRoundTrip_Success(t *testing.T) {
	t.Parallel()

	type testCase struct {
		secret int
		n, k   int
	}

	cases := []testCase{
		{secret: 0, n: 3, k: 2},
		{secret: 1, n: 5, k: 3},
		{secret: 42, n: 5, k: 2},
		{secret: 123, n: 10, k: 5},
		{secret: 1024, n: 6, k: 3},
	}

	for _, tc := range cases {
		shares, _ := Encrypt(tc.secret, tc.n, tc.k)
		if len(shares) != tc.n {
			t.Fatalf("expected %d shares, got %d", tc.n, len(shares))
		}

		subset := random.Pick(shares, tc.k)
		recovered := Decrypt(subset, tc.k)
		if recovered != tc.secret {
			t.Fatalf(
				"round-trip failed: secret=%d, got=%d (n=%d,k=%d)",
				tc.secret, recovered, tc.n, tc.k,
			)
		}
	}
}

func TestEncryptDecryptRoundTrip_Failure(t *testing.T) {
	t.Parallel()

	type testCase struct {
		secret int
		n, k   int
	}

	cases := []testCase{
		{secret: 0, n: 3, k: 2},
		{secret: 1, n: 5, k: 3},
		{secret: 42, n: 5, k: 2},
		{secret: 123, n: 10, k: 5},
		{secret: 1024, n: 6, k: 3},
	}

	for _, tc := range cases {
		shares, _ := Encrypt(tc.secret, tc.n, tc.k)
		if len(shares) != tc.n {
			t.Fatalf("expected %d shares, got %d", tc.n, len(shares))
		}

		subset := random.Pick(shares, tc.k-1)
		recovered := Decrypt(subset, tc.k-1)
		if recovered == tc.secret {
			t.Fatalf(
				"round-trip succeeded, but should have failed: secret=%d, got=%d (n=%d,k=%d)",
				tc.secret, recovered, tc.n, tc.k,
			)
		}
	}
}

func TestDecryptWithMoreThanKShares(t *testing.T) {
	t.Parallel()

	secret := 999
	n := 7
	k := 3

	shares, _ := Encrypt(secret, n, k)
	recovered := Decrypt(shares, k) // pass all n shares but k threshold

	if recovered != secret {
		t.Fatalf("expected %d, got %d when using all n shares", secret, recovered)
	}
}

func TestGenerateShareForNewUser(t *testing.T) {
	t.Parallel()

	secret := 555
	n := 5
	k := 3

	shares, coefficients := Encrypt(secret, n, k)

	newShare := GenerateShare(coefficients, n+1)

	for _, s := range shares {
		if s[0] == newShare[0] {
			t.Fatalf("new share x=%d already used", newShare[0])
		}
	}

	subset := random.Pick(shares, k-1)
	subset = append(subset, newShare)
	recovered := Decrypt(subset, k)
	if recovered != secret {
		t.Fatalf("expected %d, got %d", secret, recovered)
	}
}

func TestEncryptPanicsOnInvalidParams(t *testing.T) {
	mustPanic(t, func() {
		Encrypt(123, 0, 1)
	}, "n <= 0 should panic")

	mustPanic(t, func() {
		Encrypt(123, 1, 0)
	}, "k <= 0 should panic")

	mustPanic(t, func() {
		Encrypt(123, 2, 3)
	}, "n < k should panic")
}

func mustPanic(t *testing.T, f func(), msg string) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic: %s", msg)
		}
	}()
	f()
}
