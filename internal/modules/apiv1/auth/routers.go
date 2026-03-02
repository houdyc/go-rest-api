package auth

import (
	"github.com/gin-gonic/gin"
)

func AuthRouters(r *gin.RouterGroup) {
	authGroup := r.Group("/auth")
	{
		authGroup.POST("/register", RegisterHandler)
		authGroup.POST("/login", LoginHandler)
		authGroup.POST("/logout", LogoutHandler)
	}
}
