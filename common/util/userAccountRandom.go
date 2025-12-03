package util

import (
	"fmt"
	"math/rand"
	"time"
)

// 随机生成账号
func GenerateAccount() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%06d", r.Intn(1000000))
}
