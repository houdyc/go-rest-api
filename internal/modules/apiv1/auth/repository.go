package auth

import (
	"context"
	"errors"
	"time"

	"auth-module/internal/database"
	"auth-module/pkg/utils"

	"github.com/jackc/pgx/v5"
)

func GetUserByEmail(ctx context.Context, email string) (*User, error) {
	row := database.QueryRow(
		ctx,
		`SELECT id, username
		FROM core.account
		WHERE email = $1 
		LIMIT 1`,
		email,
	)

	var id string
	var name string
	if err := row.Scan(&id, &name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &User{ID: id, Name: name}, nil
}

func GetUserByPhone(ctx context.Context, phone string) (*User, error) {
	row := database.QueryRow(
		ctx,
		`SELECT id, username
		FROM core.account
		WHERE phone = $1 
		LIMIT 1`,
		phone,
	)

	var id string
	var name string
	if err := row.Scan(&id, &name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &User{ID: id, Name: name}, nil
}

func CreateUser(ctx context.Context, username, email, phone, password string) (*UserID, error) {
	row := database.QueryRow(
		ctx,
		`
		INSERT INTO core.account (username, email, phone, password) 
		VALUES ($1, $2, $3, $4) RETURNING id, is_active, created_at, updated_at
		`,
		username,
		email,
		phone,
		password,
	)

	var id string
	var is_active bool
	var created_at, updated_at time.Time

	if err := row.Scan(&id, &is_active, &created_at, &updated_at); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &UserID{ID: id, IsActive: is_active, CreatedAt: created_at, UpdatedAt: updated_at}, nil
}

func GetUser(ctx context.Context, email string, password string) (*UserFull, error) {
	row := database.QueryRow(
		ctx,
		`SELECT acc.id, acc.username, acc.email, acc.phone, acc.password, ur.role, acc.is_active, acc.created_at, acc.updated_at
		FROM core.account acc
		LEFT JOIN core.user_role ur  ON acc.id = ur.user_id
		WHERE acc.email = $1 AND acc.is_active = true 
		LIMIT 1`,
		email,
	)

	var user UserFull
	var storedPassword string
	if err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Phone, &storedPassword, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if !utils.CheckPassword(storedPassword, password) {
		return nil, nil
	}

	return &user, nil
}

func CreateRole(ctx context.Context, name string) (*RoleInfo, error) {
	row := database.QueryRow(
		ctx,
		`
		INSERT INTO core.role (name) 
		VALUES ($1) 
		RETURNING id
		`, 
		name,
	)

	var id int
	if err := row.Scan(&id); err != nil {
		return nil, err
	}
	return &RoleInfo{ID: id}, nil
}

func CreateUserRoleRelation(ctx context.Context, userID string, roleID int) (*UserRoleInfo, error) {
	row := database.QueryRow(
		ctx,
		`
		INSERT INTO core.user_role (user_id, role_id) 
		VALUES ($1, $2) 
		RETURNING user_id 
		`,
		userID,
		roleID,
	)
	var user_id int
	if err := row.Scan(&user_id); err != nil {
		return nil, err
	}
	return &UserRoleInfo{UserID: user_id}, nil
}