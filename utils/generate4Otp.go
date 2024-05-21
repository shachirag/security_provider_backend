package utils

import (
	"math/rand"
	"strconv"
	"time"
)

func Generate4DigitOtp() string {
	// Create a new random number generator with a specific seed
	source := rand.NewSource(time.Now().UnixNano())
	r := rand.New(source)

	randInt := r.Intn(9000) + 1000
	return strconv.Itoa(randInt)
}
