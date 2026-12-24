package main

import (
	"github.com/fazlehadii/talk/services/backend/internal/auth"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	auth.RegisterRoutes(r)
	r.Run(":8080")
}
