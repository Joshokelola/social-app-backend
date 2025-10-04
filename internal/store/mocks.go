package store

import (
	"context"
	"database/sql"
	"time"
)

func NewMockStore() Storage {
	return Storage{
		Users: &MockUserStore{},
	}
}

type MockUserStore struct{}

func (m *MockUserStore) Create(ctx context.Context, tx *sql.Tx, u *User) error {
	return nil
}
func (m *MockUserStore) GetByID(context.Context, int64) (*User, error) {
	return nil, nil
}
func (m *MockUserStore) GetByEmail(context.Context, string) (*User, error) {
	return nil, nil
}
func (m *MockUserStore) DeleteByID(context.Context, int64) error {
	return nil
}
func (m *MockUserStore) Follow(ctx context.Context, followerID, userID int64) error {
	return nil
}
func (m *MockUserStore) Unfollow(ctx context.Context, followerID, userID int64) error {
	return nil
}
func (m *MockUserStore) CreateAndInvite(ctx context.Context, u *User, token string, invitationExp time.Duration) error {
	return nil
}

func (m *MockUserStore) Activate(ctx context.Context, token string) error {
	return nil
}
func (m *MockUserStore) FetchFollowedUsersList(ctx context.Context, userID string) ([]User, error) {
	return nil, nil
}
