package wallet

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// TopUp godoc
// @Summary Top up wallet
// @Description Top up wallet balance for a user
// @Tags Wallet
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param payload body TopUpRequest true "TopUp Amount"
// @Success 200 {object} WalletResponse
// @Failure 400 {object} ErrorResponse
// @Router /wallet/topup [post]
func (h *Handler) TopUp(c *gin.Context) {
	var req TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	userID, _ := uuid.Parse(c.GetString("userID")) // ambil dari JWT middleware
	wallet, _ := h.service.GetByUserID(c.Request.Context(), userID)
	wallet, err := h.service.TopUp(c.Request.Context(), wallet.ID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, WalletResponse{
		ID:       wallet.ID,
		UserID:   wallet.UserID,
		Balance:  wallet.Balance,
		Currency: wallet.Currency,
	})
}

// GetBalance godoc
// @Summary Get wallet balance
// @Description Get current wallet balance of the user
// @Tags Wallet
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} WalletResponse
// @Failure 400 {object} ErrorResponse
// @Router /wallet/balance [get]
func (h *Handler) GetBalance(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("userID")) // ambil dari JWT middleware

	wallet, err := h.service.GetBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, WalletResponse{
		ID:       wallet.ID,
		UserID:   wallet.UserID,
		Balance:  wallet.Balance,
		Currency: wallet.Currency,
	})
}

// TopUp godoc
// @Summary Top up wallet
// @Description Top up wallet balance for a user
// @Tags Wallet
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param payload body TransferRequest true "TopUp Amount"
// @Success 200 {object} WalletResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /wallet/transfer [post]
func (h *Handler) Transfer(c *gin.Context) {
	userIDStr := c.GetString("userID")
	fromUserID, _ := uuid.Parse(userIDStr)

	fromWallet, err := h.service.GetByUserID(c.Request.Context(), fromUserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "wallet not found"})
		return
	}
	var req TransferRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	toWalletID, err := uuid.Parse(req.ToWalletID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid destination wallet id"})
		return
	}

	_, _, err = h.service.Transfer(c.Request.Context(), fromWallet.ID, toWalletID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "transfer successful"})
}

// Withdraw godoc
// @Summary Withdraw from wallet
// @Description Withdraw balance from user's wallet
// @Tags Wallet
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param payload body WithdrawRequest true "Withdraw Amount"
// @Success 200 {object} WalletResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /wallet/withdraw [post]
func (h *Handler) withdraw(c *gin.Context) {
	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	userIDStr := c.GetString("userID")
	userID, _ := uuid.Parse(userIDStr)

	wallet, err := h.service.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "wallet not found"})
		return
	}

	// Lakukan withdraw melalui service
	updatedWallet, err := h.service.Withdraw(c.Request.Context(), wallet.ID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, WalletResponse{
		ID:       updatedWallet.ID,
		UserID:   updatedWallet.UserID,
		Balance:  updatedWallet.Balance,
		Currency: updatedWallet.Currency,
	})
}
