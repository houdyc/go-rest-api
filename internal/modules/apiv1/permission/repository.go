package permission

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"auth-module/internal/database"

	"github.com/jackc/pgx/v5"
)

func GetRolePermissions(ctx context.Context, roleID string) ([]*RolePermissionInfo, error) {
	rows, err := database.Query(ctx,
		`SELECT id, role_id, service_id, mask, created_at, updated_at 
		FROM core.role_permission 
		WHERE role_id = $1 
		ORDER BY service_id`, 
		roleID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []*RolePermissionInfo
	for rows.Next() {
		var p RolePermissionInfo
		if err := rows.Scan(&p.ID, &p.RoleID, &p.ServiceID, &p.Mask, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, &p)
	}
	return perms, rows.Err()
}

func SetRolePermission(ctx context.Context, roleID int, serviceID string, mask int64) (*RolePermissionInfo, error) {
	row := database.QueryRow(
		ctx,
		`INSERT INTO core.role_permission (role_id, service_id, mask)
		VALUES ($1, $2, $3)
		ON CONFLICT (role_id, service_id) DO UPDATE SET mask = $3, updated_at = now() AT TIME ZONE 'Europe/Moscow'
		RETURNING id, role_id, service_id, mask, created_at, updated_at`,
		roleID, 
		serviceID, 
		mask,
	)
	var p RolePermissionInfo
	if err := row.Scan(&p.ID, &p.RoleID, &p.ServiceID, &p.Mask, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

func DeleteRolePermission(ctx context.Context, roleID int, serviceID string) (bool, error) {
	result, err := database.Exec(
		ctx,
		`DELETE FROM core.role_permission 
		WHERE role_id = $1 AND service_id = $2`, 
		roleID, 
		serviceID,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() > 0, nil
}

func GetUserPermissions(ctx context.Context, userID string) ([]*UserPermissionInfo, error) {
	rows, err := database.Query(
		ctx,
		`SELECT id, user_id, service_id, exception, exclusion, created_at, updated_at 
		FROM core.user_permission 
		WHERE user_id = $1 
		ORDER BY service_id`, 
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []*UserPermissionInfo
	for rows.Next() {
		var p UserPermissionInfo
		if err := rows.Scan(&p.ID, &p.UserID, &p.ServiceID, &p.Exception, &p.Exclusion, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, &p)
	}
	return perms, rows.Err()
}

func SetUserPermission(ctx context.Context, req SetUserPermissionRequest) (*UserPermissionInfo, error) {
	row := database.QueryRow(ctx,
		`SELECT id, exception, exclusion FROM core.user_permission WHERE user_id = $1 AND service_id = $2`,
		req.UserID, req.ServiceID)

	var existingID int
	var existingException, existingExclusion int64
	err := row.Scan(&existingID, &existingException, &existingExclusion)

	if errors.Is(err, pgx.ErrNoRows) {
		exception := int64(0)
		exclusion := int64(0)
		if req.Exception != nil {
			exception = *req.Exception
		}
		if req.Exclusion != nil {
			exclusion = *req.Exclusion
		}
		insertRow := database.QueryRow(
			ctx,
			`INSERT INTO core.user_permission (user_id, service_id, exception, exclusion)
			VALUES ($1, $2, $3, $4)
			RETURNING id, user_id, service_id, exception, exclusion, created_at, updated_at`,
			req.UserID, 
			req.ServiceID, 
			exception, 
			exclusion,
		)
		var p UserPermissionInfo
		if err := insertRow.Scan(&p.ID, &p.UserID, &p.ServiceID, &p.Exception, &p.Exclusion, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		return &p, nil
	} else if err != nil {
		return nil, err
	}

	var setClauses []string
	var args []any
	argIdx := 1

	if req.Exception != nil {
		setClauses = append(
			setClauses, 
			fmt.Sprintf(
				"exception = $%d", 
				argIdx,
			),
		)
		args = append(
			args, 
			*req.Exception,
		)
		argIdx++
	}
	if req.Exclusion != nil {
		setClauses = append(
			setClauses, 
			fmt.Sprintf("exclusion = $%d", argIdx),
		)
		args = append(
			args, 
			*req.Exclusion,
		)
		argIdx++
	}
	if len(setClauses) == 0 {
		return &UserPermissionInfo{ID: existingID, UserID: req.UserID, ServiceID: req.ServiceID, Exception: existingException, Exclusion: existingExclusion}, nil
	}

	setClauses = append(setClauses, "updated_at = now() AT TIME ZONE 'Europe/Moscow'")
	query := fmt.Sprintf(
		`UPDATE core.user_permission 
		SET %s 
		WHERE id = $%d 
		RETURNING id, user_id, service_id, exception, exclusion, created_at, updated_at`,
		strings.Join(setClauses, ", "), 
		argIdx,
	)
	args = append(args, existingID)

	updateRow := database.QueryRow(ctx, query, args...)
	var p UserPermissionInfo
	if err := updateRow.Scan(&p.ID, &p.UserID, &p.ServiceID, &p.Exception, &p.Exclusion, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

func DeleteUserPermission(ctx context.Context, userID int, serviceID string) (bool, error) {
	result, err := database.Exec(
		ctx,
		`DELETE FROM core.user_permission 
		WHERE user_id = $1 AND service_id = $2`, 
		userID, 
		serviceID,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() > 0, nil
}
