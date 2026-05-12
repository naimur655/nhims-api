package auth

import (
	"context"
	"fmt"
	"time"

	"nhims/pkg/redisstore"
)

const sessionPrefix = "session:"

func saveSession(userID, token string, expiry time.Duration) error {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", sessionPrefix, userID)
	return redisstore.Client.Set(ctx, key, token, expiry).Err()
}

func getSession(userID string) (string, error) {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", sessionPrefix, userID)
	return redisstore.Client.Get(ctx, key).Result()
}

func deleteSession(userID string) error {
	ctx := context.Background()
	key := fmt.Sprintf("%s%s", sessionPrefix, userID)
	return redisstore.Client.Del(ctx, key).Err()
}
