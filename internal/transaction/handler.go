package transaction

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

// CreateTransaction godoc
// @Summary Create a transaction
// @Description Create TOPUP, TRANSFER, or WITHDRAW transaction
// @Tags Transactions
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param payload body CreateTransactionRequest true "Transaction payload"
// @Success 200 {object} TransactionResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /transactions [post]
func (h *Handler) CreateTransaction(c *gin.Context) {
	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	walletID, _ := uuid.Parse(c.GetString("walletID"))
	tx, err := h.service.CreateTransaction(c.Request.Context(), walletID, req.Type, req.Amount, req.ReferenceID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, TransactionResponse{
		ID:          tx.ID,
		WalletID:    tx.WalletID,
		Type:        tx.Type,
		Amount:      tx.Amount,
		Status:      tx.Status,
		ReferenceID: tx.ReferenceID,
	})
}
