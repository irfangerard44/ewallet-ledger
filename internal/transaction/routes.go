package transaction

import (
	"ewallet-ledger/pkg/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, h *Handler, jwtManager *auth.JWTManager) {
	group := r.Group("/transactions")
	group.Use(auth.JWTMiddleware(jwtManager))
	{
		group.POST("", h.CreateTransaction)
	}
}
