package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.Engine) {
	r.POST("/signup", SignupHandler)
	r.POST("/login", LoginHandler)
}
