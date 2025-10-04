package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"social-app-backend/internal/store"
	"time"

	"github.com/go-redis/redis/v8"
)

type UserStore struct {
	rdb *redis.Client
}

const UserExpTime = time.Minute

func (s *UserStore) Get(ctx context.Context, userID int64) (*store.User, error) {
	//The sprintf is used to construct a unique key
	cacheKey := fmt.Sprintf("user-%d", userID)
	data, err := s.rdb.Get(ctx, cacheKey).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	//if data == "" {
	//	return nil, nil
	//}
	var user store.User
	err = json.Unmarshal([]byte(data), &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (s *UserStore) Set(ctx context.Context, user *store.User) error {
	if user == nil {
		return errors.New("user is nil")
	}
	cacheKey := fmt.Sprintf("user-%d", user.Id)
	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}
	err = s.rdb.Set(ctx, cacheKey, string(jsonData), UserExpTime).Err()
	if err != nil {
		return err
	}
	return nil
}
