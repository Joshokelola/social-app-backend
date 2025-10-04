package cache

import (
	"context"
	"social-app-backend/internal/store"
)

func NewMockStore() Storage {
	return Storage{
		Users: &MockUser{},
	}
}

type MockUser struct{}

func (m *MockUser) Get(ctx context.Context, id int64) (*store.User, error) {
	return nil, nil
}
func (m *MockUser) Set(context.Context, *store.User) error {
	return nil
}
