package handler

import (
	"context"
	"errors"
	"net/http"

	paymentdomain "github.com/ap2/order-service/internal/payment/domain"
	paymentusecase "github.com/ap2/order-service/internal/payment/usecase"
	"github.com/gin-gonic/gin"
)

type paymentUseCase interface {
	ProcessPayment(ctx context.Context, input paymentusecase.ProcessPaymentInput) (*paymentdomain.Payment, error)
	GetPayment(ctx context.Context, id string) (*paymentdomain.Payment, error)
	GetPaymentByOrderID(ctx context.Context, orderID string) (*paymentdomain.Payment, error)
}

type Handler struct {
	uc paymentUseCase
}

func NewHandler(uc paymentUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.Health)
	r.POST("/payments", h.ProcessPayment)
	r.GET("/payments/:id", h.GetPayment)
	r.GET("/payments/order/:orderID", h.GetPaymentByOrderID)
}

type processPaymentRequest struct {
	OrderID string `json:"order_id" binding:"required"`
	Amount  int64  `json:"amount" binding:"required,gt=0"`
}

type paymentResponse struct {
	ID            string `json:"id"`
	OrderID       string `json:"order_id"`
	TransactionID string `json:"transaction_id"`
	Amount        int64  `json:"amount"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

func toResponse(p *paymentdomain.Payment) paymentResponse {
	return paymentResponse{
		ID:            p.ID,
		OrderID:       p.OrderID,
		TransactionID: p.TransactionID,
		Amount:        p.Amount,
		Status:        p.Status,
		CreatedAt:     p.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) ProcessPayment(c *gin.Context) {
	var req processPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := h.uc.ProcessPayment(c.Request.Context(), paymentusecase.ProcessPaymentInput{
		OrderID: req.OrderID,
		Amount:  req.Amount,
	})
	if err != nil {
		switch {
		case errors.Is(err, paymentdomain.ErrOrderIDRequired), errors.Is(err, paymentdomain.ErrInvalidAmount):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, toResponse(payment))
}

func (h *Handler) GetPayment(c *gin.Context) {
	payment, err := h.uc.GetPayment(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, paymentdomain.ErrPaymentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, toResponse(payment))
}

func (h *Handler) GetPaymentByOrderID(c *gin.Context) {
	payment, err := h.uc.GetPaymentByOrderID(c.Request.Context(), c.Param("orderID"))
	if err != nil {
		if errors.Is(err, paymentdomain.ErrPaymentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, toResponse(payment))
}
