package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	mrand "math/rand"
	"time"

	"nhims/pkg/redisstore"
)

const (
	otpPrefix        = "otp:"
	resetTokenPrefix = "reset:"
	otpTTL           = 5 * time.Minute
	resetTokenTTL    = 15 * time.Minute
)

func generateOTP() string {
	r := mrand.New(mrand.NewSource(time.Now().UnixNano()))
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

func generateResetToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func saveResetToken(token, phone string) error {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", resetTokenPrefix, token)
	return redisstore.Client.Set(ctx, key, phone, resetTokenTTL).Err()
}

func getPhoneFromResetToken(token string) (string, error) {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", resetTokenPrefix, token)
	return redisstore.Client.Get(ctx, key).Result()
}

func deleteResetToken(token string) error {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", resetTokenPrefix, token)
	return redisstore.Client.Del(ctx, key).Err()
}
