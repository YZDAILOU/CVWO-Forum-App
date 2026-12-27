package models

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Model to insert user into the database
// creating User struct, to store the return item
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// UserCredentials is used internally when verifying a login.
type UserCredentials struct {
	User         User   `json:"user"`
	PasswordHash string `json:"-"`
}

type UserModel struct {
	DB *pgxpool.Pool
}

var ErrUsernameTaken = errors.New("username already taken")

func (model *UserModel) Create(ctx context.Context, username string, passwordHash string) (User, error) {
	var user User
	//run the sql query to insert user into db
	err := model.DB.QueryRow(ctx, `
		INSERT INTO public.users (username, password_hash)
		VALUES ($1, $2)
		RETURNING id::text, username, role, status, created_at
	`, username, passwordHash).Scan(&user.ID, &user.Username, &user.Role, &user.Status, &user.CreatedAt)

	//if err is not nil, means the sql query failed with error, hence we will handle the error
	if err != nil {
		var pgErr *pgconn.PgError
		//specifically check for duplicate username error.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_username_key" {
			return User{}, ErrUsernameTaken
		}
		return User{}, err
	}

	//If no error, simply return the user struct containing username, id and created timestamp
	return user, nil
}

// Login
func (model *UserModel) FindByUsername(ctx context.Context, username string) (UserCredentials, error) {
	var credentials UserCredentials

	err := model.DB.QueryRow(ctx, `
        SELECT id::text, username, password_hash, role, status, created_at
        FROM public.users
        WHERE username = $1
    `, username).Scan(
		&credentials.User.ID,
		&credentials.User.Username,
		&credentials.PasswordHash,
		&credentials.User.Role,
		&credentials.User.Status,
		&credentials.User.CreatedAt,
	)

	return credentials, err
}

// Get role and status of user by ID
func (m *UserModel) GetRoleAndStatus(ctx context.Context, id string) (string, string, error) {
	var role, status string

	err := m.DB.QueryRow(ctx, `
        SELECT role, status
        FROM public.users
        WHERE id = $1
    `, id).Scan(&role, &status)

	return role, status, err
}
