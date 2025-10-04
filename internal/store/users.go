package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Id        int64    `json:"id"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Username  string   `json:"user_name"`
	Email     string   `json:"email"`
	Password  Password `json:"-"`
	CreatedAt string   `json:"created_at"`
	IsActive  bool     `json:"is_active"`
	RoleId    int64    `json:"role_id"`
	Role      Role     `json:"role"`
}

type Password struct {
	Text *string
	Hash []byte
}

func (p *Password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	p.Text = &text
	p.Hash = hash
	return nil
}

type Follower struct {
	FollowerId int64  `json:"follower_id"`
	UserId     int64  `json:"user_id"`
	CreatedAt  string `json:"created_at"`
}
type UserStore struct {
	db *sql.DB
}

func (u *UserStore) Create(ctx context.Context, tx *sql.Tx, user *User) error {
	query := `INSERT INTO users (first_name, last_name, username, email, password, role_id) VALUES ($1, $2, $3, $4, $5, (SELECT id FROM roles WHERE name = $6)) RETURNING id, created_at`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	role := user.Role.Name
	if role == "" {
		role = "user"
	}
	err := tx.QueryRowContext(ctx,
		query,
		user.FirstName,
		user.LastName,
		user.Username,
		user.Email,
		user.Password.Hash,
		role,
	).Scan(&user.Id, &user.CreatedAt)
	if err != nil {
		switch {
		case err.Error() == `pq: duplicate key value violates unique constraint "users_email_key"`:
			return ErrDuplicateEmail
		case err.Error() == `pq: duplicate key value violates unique constraint "users_username_key"`:
			return ErrDuplicateUsername
		default:
			return err
		}
	}
	return nil
}

func (u *UserStore) DeleteByID(ctx context.Context, userID int64) error {
	return withTx(u.db, ctx, func(tx *sql.Tx) error {
		if err := u.delete(ctx, tx, userID); err != nil {
			return err
		}
		if err := u.deleteUserInvitationById(ctx, tx, userID); err != nil {
			return err
		}

		return nil
	})
}

func (u *UserStore) GetByID(ctx context.Context, id int64) (*User, error) {
	query := `
SELECT users.id, first_name, last_name, username, email, password, created_at, roles.* 
FROM users
JOIN roles ON (users.role_id = roles.id)
WHERE users.id=$1 AND is_active=true`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	user := &User{}
	err := u.db.QueryRowContext(ctx, query, id).Scan(
		&user.Id,
		&user.FirstName,
		&user.LastName,
		&user.Username,
		&user.Email,
		&user.Password.Hash,
		&user.CreatedAt,
		&user.Role.ID,
		&user.Role.Name,
		&user.Role.Level,
		&user.Role.Description,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	return user, nil
}

func (u *UserStore) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `
SELECT id, first_name, last_name, username, email, password, created_at
FROM users WHERE email=$1 AND is_active=true`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	user := &User{}
	err := u.db.QueryRowContext(ctx, query, email).Scan(
		&user.Id,
		&user.FirstName,
		&user.LastName,
		&user.Username,
		&user.Email,
		&user.Password.Hash,
		&user.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}

	}
	return user, nil
}

func (u *UserStore) Follow(ctx context.Context, followerID, userID int64) error {
	query := `
INSERT INTO followers (follower_id, user_id)
VALUES ($1, $2)
`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	_, err := u.db.ExecContext(ctx, query, followerID, userID)
	return err
}
func (u *UserStore) Unfollow(ctx context.Context, followerID, userID int64) error {
	query := `
DELETE FROM followers
WHERE follower_id=$1 AND user_id=$2
`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	_, err := u.db.ExecContext(ctx, query, followerID, userID)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrConflict
		}
	}

	return nil
}

func (u *UserStore) CreateAndInvite(ctx context.Context, user *User, token string, invitationExp time.Duration) error {

	return withTx(u.db, ctx, func(tx *sql.Tx) error {
		// transaction wrapper
		// create the user
		if err := u.Create(ctx, tx, user); err != nil {
			return err
		}
		// create the user invite
		if err := u.createUserInvitation(ctx, tx, token, invitationExp, user.Id); err != nil {
			return err
		}
		return nil
	})
}

func (u *UserStore) createUserInvitation(ctx context.Context, tx *sql.Tx, token string, invitationExp time.Duration, userId int64) error {
	query := `
INSERT INTO user_invitations (token, user_id, expiry)
VALUES ($1, $2, $3)`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	_, err := tx.ExecContext(ctx, query, token, userId, time.Now().Add(invitationExp))
	if err != nil {
		return err

	}
	return nil
}

func (u *UserStore) Activate(ctx context.Context, token string) error {
	return withTx(u.db, ctx, func(tx *sql.Tx) error {
		//find user token belongs to
		user, err := u.getUserFromInviteToken(ctx, tx, token)
		if err != nil {
			return err
		}
		// update the user
		user.IsActive = true
		if err := u.update(ctx, tx, user); err != nil {
			return err
		}

		//clean invite
		if err := u.deleteUserInvitation(ctx, tx, token); err != nil {
			return err
		}

		return nil
	})
}
func (u *UserStore) FetchFollowedUsersList(ctx context.Context, userID string) ([]User, error) {
	query := `
SELECT u.id, u.first_name, u.last_name, u.username, u.email
FROM followers f
JOIN users u ON f.user_id = u.id
WHERE f.follower_id = $1`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	var users []User
	rows, err := u.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	for rows.Next() {
		user := User{}
		err := rows.Scan(
			&user.Id,
			&user.FirstName,
			&user.LastName,
			&user.Username,
			&user.Email,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (u *UserStore) deleteUserInvitation(ctx context.Context, tx *sql.Tx, token string) error {
	query := `DELETE FROM user_invitations WHERE token=$1`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	_, err := tx.ExecContext(ctx, query, token)
	if err != nil {
		return err
	}
	return nil
}
func (u *UserStore) deleteUserInvitationById(ctx context.Context, tx *sql.Tx, userId int64) error {
	query := `DELETE FROM user_invitations WHERE user_id=$1`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	_, err := tx.ExecContext(ctx, query, userId)
	if err != nil {
		return err
	}
	return nil
}

func (u *UserStore) getUserFromInviteToken(ctx context.Context, tx *sql.Tx, token string) (*User, error) {
	query := `
SELECT u.id, u.username, u.email, u.created_at, u.is_active
FROM users u
JOIN user_invitations ui ON ui.user_id = u.id
WHERE ui.token=$1 
`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	hash := sha256.Sum256([]byte(token))

	hashToken := hex.EncodeToString(hash[:])
	user := &User{}
	err := tx.QueryRowContext(ctx, query, hashToken).Scan(
		&user.Id,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
		&user.IsActive,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	return user, nil
}

func (u *UserStore) update(ctx context.Context, tx *sql.Tx, user *User) error {
	query := `
UPDATE users SET username=$1, email=$2, is_active=$3 WHERE id=$4`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	_, err := tx.ExecContext(ctx, query, user.Username, user.Email, user.IsActive, user.Id)
	if err != nil {
		return err
	}
	return nil

}
func (u *UserStore) delete(ctx context.Context, tx *sql.Tx, userID int64) error {
	query := `DELETE FROM users WHERE id=$1`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	_, err := tx.ExecContext(ctx, query, userID)
	if err != nil {
		return err
	}
	return nil
}
