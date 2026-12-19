package helpers

import (
	"log"
	"math/rand/v2"
)

func GetRandom(min, max int) int {
	randomNum := min + rand.IntN(max-min+1)
	log.Println(randomNum)
	return randomNum
}