package utils

import (
    "fmt"
    "math/rand"
    "time"
)

func GenerateRandomKey(mid string) string {
    rand.Seed(time.Now().UnixNano())
    num := rand.Intn(1000000)
    return fmt.Sprintf("ksf-%s-%06d", mid, num)
}