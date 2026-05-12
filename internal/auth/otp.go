package auth

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"nhims/pkg/redisstore"
)

const (
	otpPrefix = "otp:"
	otpTTL    = 5 * time.Minute
)

func generateOTP() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%06d", r.Intn(1000000))
}

func saveOTP(phone, otp string) error {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", otpPrefix, phone)
	return redisstore.Client.Set(ctx, key, otp, otpTTL).Err()
}

func verifyOTP(phone, otp string) bool {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", otpPrefix, phone)
	stored, err := redisstore.Client.Get(ctx, key).Result()
	if err != nil {
		return false
	}
	return stored == otp
}

func deleteOTP(phone string) error {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", otpPrefix, phone)
	return redisstore.Client.Del(ctx, key).Err()
}
