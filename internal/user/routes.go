package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.Engine, handler *Handler) {
	r.POST("/register", handler.Register)
	r.POST("/login", handler.Login)
}
