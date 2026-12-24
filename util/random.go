package util

import (
	"fmt"
	"math/rand"
	"strings"
)

const alphabet string = "abcdefghijklmnopqrstuvwxyz"

var currencies = [...]string{USD, EUR, INR}

func GenerateRandomNumber(min int, max int) int {
	return rand.Intn(max-min) + min
}

func GenerateRandomBalance() int64 {
	return int64(GenerateRandomNumber(1, 10000))
}

func GenerateRandomString(n int) string {
	var builder strings.Builder

	for range n {
		sb := alphabet[rand.Intn(len(alphabet))]
		builder.WriteByte(sb)
	}

	return builder.String()
}

func GenerateRandomEmail() string {
	return fmt.Sprintf("%s%s", GenerateRandomString(5), "@email.com")
}

func GenerateRandomCurrency() string {
	return currencies[rand.Intn(len(currencies))]
}
