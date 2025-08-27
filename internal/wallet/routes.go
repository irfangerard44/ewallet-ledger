package wallet

import (
	"ewallet-ledger/pkg/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, h *Handler, jwtManager *auth.JWTManager) {
	authMiddleware := auth.JWTMiddleware(jwtManager)

	walletGroup := r.Group("/wallet")
	walletGroup.Use(authMiddleware)
	{
		walletGroup.POST("/topup", h.TopUp)
		walletGroup.GET("/balance", h.GetBalance)
		walletGroup.POST("/transfer", h.Transfer)
		walletGroup.POST("/withdraw", h.withdraw)
	}
}
