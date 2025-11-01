package utils

import (
	"fmt"
	"math/rand"
	"time"
)

// KeyGenerator Interface - Strategy Pattern
// ใช้สำหรับ generate key ในรูปแบบต่างๆ
type KeyGenerator interface {
	Generate(mid string) string
	GetPrefix() string
}

// KSFKeyGenerator - Concrete Strategy สำหรับ generate KSF key
type KSFKeyGenerator struct {
	prefix string
}

// NewKSFKeyGenerator - Factory Method สำหรับสร้าง KSFKeyGenerator
func NewKSFKeyGenerator() KeyGenerator {
	return &KSFKeyGenerator{
		prefix: "ksf",
	}
}

func (g *KSFKeyGenerator) Generate(mid string) string {
	rand.Seed(time.Now().UnixNano())
	num := rand.Intn(1000000)
	return fmt.Sprintf("%s-%s-%06d", g.prefix, mid, num)
}

func (g *KSFKeyGenerator) GetPrefix() string {
	return g.prefix
}

// GenerateRandomKey - Backward compatibility function
// ใช้ Factory Pattern โดยสร้าง default generator
func GenerateRandomKey(mid string) string {
	generator := NewKSFKeyGenerator()
	return generator.Generate(mid)
}
