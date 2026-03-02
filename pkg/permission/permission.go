package permission

import (
	"net/http"

	"auth-module/internal/database"
	"auth-module/internal/redis"
	"auth-module/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Permission uint64

func (p Permission) Has(required Permission) bool {
	return p&required == required
}

func CalcEffective(roleMask, exception, exclusion Permission) Permission {
	return (roleMask | exception) &^ exclusion
}

func RequirePermission(serviceID string, required Permission) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		sessionToken, err := ctx.Cookie("session_id")
		if err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized, 
				gin.H{"error": "Unauthorized"},
			)
			return
		}

		jwtToken, err := redis.Get(ctx.Request.Context(), "session_id:"+sessionToken)
		if err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized, 
				gin.H{"error": "Session expired"},
			)
			return
		}

		account, err := utils.DecodeAccessToken(jwtToken)
		if err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized, 
				gin.H{"error": "Invalid token"},
			)
			return
		}

		userID, ok := account["id"].(string)
		if !ok || userID == "" {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized, 
				gin.H{"error": "Invalid token payload"},
			)
			return
		}

		ctx.Set("user_id", userID)
		if email, ok := account["email"].(string); ok {
			ctx.Set("email", email)
		}
		if username, ok := account["username"].(string); ok {
			ctx.Set("username", username)
		}

		var roleMask, exception, exclusion int64

		row := database.QueryRow(
			ctx.Request.Context(),
			`SELECT 
				COALESCE((
					SELECT BIT_OR(rp.mask) 
					FROM core.user_role ur
					JOIN core.role_permission rp ON rp.role_id = ur.role_id AND rp.service_id = $2
					JOIN core.role r ON r.id = ur.role_id AND r.is_active = true
					WHERE ur.user_id = $1
				), 0) AS role_mask,
				COALESCE(up.exception, 0) AS exception,
				COALESCE(up.exclusion, 0) AS exclusion
			FROM (SELECT 1) AS dummy
			LEFT JOIN core.user_permission up ON up.user_id = $1 AND up.service_id = $2`,
			userID, 
			serviceID,
		)

		if err := row.Scan(&roleMask, &exception, &exclusion); err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusInternalServerError, 
				gin.H{"error": "Failed to check permissions"},
			)
			return
		}

		effective := CalcEffective(Permission(roleMask), Permission(exception), Permission(exclusion))

		if !effective.Has(required) {
			ctx.AbortWithStatusJSON(
				http.StatusForbidden, 
				gin.H{"error": "Forbidden"},
			)
			return
		}

		ctx.Next()
	}
}
