package account

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"auth-module/internal/database"

	"github.com/jackc/pgx/v5"
)

func GetAccountById(ctx context.Context, id string) (*AccountInfo, error) {
	row := database.QueryRow(
		ctx,
		`
		SELECT id, username, email, phone, created_at, updated_at 
		FROM core.account 
		WHERE id = $1
		`,
		id,
	)

	var account AccountInfo
	if err := row.Scan(
		&account.ID,
		&account.Username,
		&account.Email,
		&account.Phone,
		&account.Created_at,
		&account.Updated_at,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &AccountInfo{
		ID:         account.ID,
		Username:   account.Username,
		Email:      account.Email,
		Phone:      account.Phone,
		Created_at: account.Created_at,
		Updated_at: account.Updated_at,
	}, nil
}

func GetAccountList(ctx context.Context) ([]*AccountListInfo, error) {
	rows, err := database.Query(
		ctx,
		`
		SELECT id, username, email, phone, created_at, updated_at 
		FROM core.account
		ORDER BY created_at DESC
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*AccountListInfo
	for rows.Next() {
		var account AccountListInfo
		if err := rows.Scan(
			&account.ID,
			&account.Username,
			&account.Email,
			&account.Phone,
			&account.Created_at,
			&account.Updated_at,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, &account)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return accounts, nil
}

func UpdateAccount(ctx context.Context, id string, req UpdateAccountRequest) error {
	setClauses := []string{}
	args := []any{}
	argIdx := 1

	if req.Username != nil {
		setClauses = append(setClauses, fmt.Sprintf("username = $%d", argIdx))
		args = append(args, *req.Username)
		argIdx++
	}
	if req.Email != nil {
		setClauses = append(setClauses, fmt.Sprintf("email = $%d", argIdx))
		args = append(args, *req.Email)
		argIdx++
	}
	if req.Phone != nil {
		setClauses = append(setClauses, fmt.Sprintf("phone = $%d", argIdx))
		args = append(args, *req.Phone)
		argIdx++
	}
	if req.Password != nil {
		setClauses = append(setClauses, fmt.Sprintf("password = $%d", argIdx))
		args = append(args, *req.Password)
		argIdx++
	}

	if len(setClauses) == 0 {
		return nil
	}

	setClauses = append(setClauses, fmt.Sprintf("updated_at = now() AT TIME ZONE 'Europe/Moscow'"))

	query := fmt.Sprintf(
		`
		UPDATE core.account 
		SET %s 
		WHERE id = $%d
		`,
		strings.Join(setClauses, ", "),
		argIdx,
	)
	args = append(args, id)

	_, err := database.Exec(ctx, query, args...)
	return err
}

func DeleteAccount(ctx context.Context, id string) (bool, error) {
	result, err := database.Exec(
		ctx,
		`UPDATE core.account 
		SET is_active = false, updated_at = now() AT TIME ZONE 'Europe/Moscow' 
		WHERE id = $1 AND is_active = true`,
		id,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() > 0, nil
}

func RestoreAccount(ctx context.Context, id string) (bool, error) {
	result, err := database.Exec(
		ctx,
		`UPDATE core.account 
		SET is_active = true 
		WHERE id = $1 AND is_active = false`,
		id,
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() > 0, nil
}

func GetRoles(ctx context.Context) ([]*RoleInfo, error) {
	rows, err := database.Query(
		ctx, 
		`SELECT 
			id, 
			name, 
			is_active, 
			created_at, 
			updated_at 
		FROM core.role 
		ORDER BY id
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []*RoleInfo
	for rows.Next() {
		var r RoleInfo
		if err := rows.Scan(&r.ID, &r.Name, &r.IsActive, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, &r)
	}
	return roles, rows.Err()
}

func CreateRole(ctx context.Context, name string) (*RoleInfo, error) {
	row := database.QueryRow(
		ctx,
		`INSERT INTO core.role (name) 
		VALUES ($1) 
		RETURNING id, name, is_active, created_at, updated_at`, 
		name,
	)
	var r RoleInfo
	if err := row.Scan(&r.ID, &r.Name, &r.IsActive, &r.CreatedAt, &r.UpdatedAt); err != nil {
		return nil, err
	}
	return &r, nil
}

func UpdateRole(ctx context.Context, id string, req UpdateRoleRequest) error {
	var setClauses []string
	var args []any
	argIdx := 1

	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *req.IsActive)
		argIdx++
	}
	if len(setClauses) == 0 {
		return nil
	}

	setClauses = append(setClauses, "updated_at = now() AT TIME ZONE 'Europe/Moscow'")
	query := fmt.Sprintf(
		`UPDATE core.role SET %s WHERE id = $%d`, 
		strings.Join(setClauses, ", "), 
		argIdx,
	)
	args = append(args, id)

	_, err := database.Exec(ctx, query, args...)
	return err
}

func AssignUserRole(ctx context.Context, userID, roleID int) error {
	_, err := database.Exec(
		ctx,
		`INSERT INTO core.user_role (user_id, role_id) 
		VALUES ($1, $2) ON CONFLICT DO NOTHING`, 
		userID, 
		roleID,
	)
	return err
}

func RemoveUserRole(ctx context.Context, userID, roleID int) (bool, error) {
	result, err := database.Exec(
		ctx,
		`DELETE FROM core.user_role 
		WHERE user_id = $1 AND role_id = $2`, 
		userID, 
		roleID,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() > 0, nil
}
