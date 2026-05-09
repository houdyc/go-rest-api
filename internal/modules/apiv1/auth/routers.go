package auth

import (
	"github.com/oaswrap/spec/adapter/ginopenapi"
	"github.com/oaswrap/spec/option"
)

func AuthRouters(r ginopenapi.Router) {
	authGroup := r.Group("/auth")

	authGroup.POST("/register", RegisterHandler).With(
		option.Summary("Register a new user"),
		option.Tags("auth"),
		option.Request(new(RegisterRequest)),
		option.Response(201, new(SessionResponse)),
	)

	authGroup.POST("/login", LoginHandler).With(
		option.Summary("Login"),
		option.Tags("auth"),
		option.Request(new(LoginRequest)),
		option.Response(200, new(SessionResponse)),
	)

	authGroup.POST("/logout", LogoutHandler).With(
		option.Summary("Logout"),
		option.Tags("auth"),
		option.Response(200, nil),
	)
}
