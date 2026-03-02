package auth

import (
	"auth-module/internal/redis"
	"auth-module/pkg/logger"
	"auth-module/pkg/utils"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RegisterHandler godoc
// @Summary      Register a new user
// @Description  Creates a new user account with username, email, phone and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        payload  body      RegisterRequest  true  "Register payload"
// @Success      201      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      403      {object}  map[string]interface{}
// @Failure      500      {object}  map[string]interface{}
// @Router       /api/v1/auth/register [post]
func RegisterHandler(ctx *gin.Context) {
	var req RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Not all fields filled correctly."},
		)
		return
	}

	email_user, email_err := GetUserByEmail(ctx.Request.Context(), req.Email)

	if email_err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to check existing user."},
		)
		return
	}

	if email_user != nil {
		ctx.JSON(http.StatusForbidden,
			gin.H{"error": "User with this email already exists."},
		)
		return
	}

	phone_user, phone_err := GetUserByPhone(ctx.Request.Context(), req.Phone)

	if phone_err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to check existing user."},
		)
		return
	}

	if phone_user != nil {
		ctx.JSON(http.StatusForbidden,
			gin.H{"error": "User with this phone already exists."},
		)
		return
	}

	hashed_password := utils.HashPassword(req.Password)

	user, err := CreateUser(ctx.Request.Context(), req.Username, req.Email, req.Phone, hashed_password)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to create user."},
		)
		return
	}
	role, err := CreateRole(ctx.Request.Context(), "user")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to create role."},
		)
		return
	}

	_, err = CreateUserRoleRelation(ctx.Request.Context(), user.ID, role.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to assign role to user."},
		)
		return
	}

	jwt, err := utils.CreateAccessToken(
		utils.AccessTokenPayload{
			ID:        user.ID,
			Email:     req.Email,
			Phone:     req.Phone,
			Username:  req.Username,
			Role:      role.ID,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to create session."},
		)
		return
	}

	sessionToken, err := utils.EncryptSession(jwt.AccessToken)
	if err != nil {
		log.Printf("Failed to encrypt session: %v", err)
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to encrypt session."},
		)
		return
	}

	err = redis.Set(
		ctx.Request.Context(),
		"session_id:"+sessionToken,
		jwt.AccessToken,
		24*time.Hour,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to save session."},
		)
		return
	}

	secure := ctx.Request.TLS != nil
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(
		"session_id",
		sessionToken,
		int((24 * time.Hour).Seconds()),
		"/",
		"",
		secure,
		true,
	)

	ctx.JSON(http.StatusCreated, gin.H{"session_id": sessionToken})
	return
}

// LoginHandler godoc
// @Summary      Login a user
// @Description  Authenticates a user with email and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        payload  body      LoginRequest  true  "Login payload"
// @Success      200      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      403      {object}  map[string]interface{}
// @Failure      500      {object}  map[string]interface{}
// @Router       /api/v1/auth/login [post]
func LoginHandler(ctx *gin.Context) {
	lg := logger.New()
	_, err := ctx.Cookie("session_id")
	if err == nil {
		ctx.JSON(http.StatusForbidden,
			gin.H{"error": "You are already logged in."},
		)
		return
	}
	var req LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Not all fields filled correctly."},
		)
		return
	}

	user, err := GetUser(ctx.Request.Context(), req.Email, req.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to authenticate user."},
		)
		return
	}

	if user == nil {
		ctx.JSON(http.StatusForbidden,
			gin.H{"error": "Invalid email or password."},
		)
		return
	}

	jwt, err := utils.CreateAccessToken(
		utils.AccessTokenPayload{
			ID:        user.ID,
			Email:     user.Email,
			Phone:     user.Phone,
			Username:  user.Username,
			Role:      user.Role,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to create session."},
		)
		lg.Error("Failed to create session", logger.Field(err.Error()))
		return
	}

	sessionToken, err := utils.EncryptSession(jwt.AccessToken)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to encrypt session."},
		)
		lg.Error("Failed to encrypt session", logger.Field(err.Error()))
		return
	}

	err = redis.Set(
		ctx.Request.Context(),
		"session_id:"+sessionToken,
		jwt.AccessToken,
		24*time.Hour,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to save session."},
		)
		lg.Error("Failed to save session", logger.Field(err.Error()))
		return
	}

	// secure := ctx.Request.TLS != nil
	secure := false
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(
		"session_id",
		sessionToken,
		int((24 * time.Hour).Seconds()),
		"/",
		"",
		secure,
		true,
	)
	ctx.JSON(http.StatusOK, SessionResponse{Session: sessionToken})
	return
}

// LogoutHandler godoc
// @Summary      Logout a user
// @Description  Logs out a user by deleting their session
// @Tags         auth
// @Produce      json
// @Success      204      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      403      {object}  map[string]interface{}
// @Failure      500      {object}  map[string]interface{}
// @Router       /api/v1/auth/logout [post]
func LogoutHandler(ctx *gin.Context) {
	session_token, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "No session found."},
		)
		return
	}

	err = redis.Del(ctx.Request.Context(), "session_id:"+session_token)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to delete session."},
		)
		return
	}

	// secure := ctx.Request.TLS != nil
	secure := false
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(
		"session_id",
		"",
		-1,
		"/",
		"",
		secure,
		true,
	)

	ctx.JSON(http.StatusNoContent,
		gin.H{"message": "Logged out successfully."},
	)
}
