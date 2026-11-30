package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
)

type orderItemDTO struct {
	ID             string  `json:"id"`
	OfferID        string  `json:"offer_id"`
	ProductName    string  `json:"product_name"`
	SellerName     string  `json:"seller_name"`
	UnitPriceCents int64   `json:"unit_price_cents"`
	Quantity       int     `json:"quantity"`
	ImageURL       *string `json:"image_url"`
}

// orderItemDetailDTO adds keys. Only the order detail endpoint uses it.
type orderItemDetailDTO struct {
	orderItemDTO
	Keys []string `json:"keys"`
}

type orderDTO struct {
	ID         string         `json:"id"`
	Status     string         `json:"status"`
	TotalCents int64          `json:"total_cents"`
	Currency   string         `json:"currency"`
	CreatedAt  time.Time      `json:"created_at"`
	Items      []orderItemDTO `json:"items"`
}

type orderDetailDTO struct {
	ID         string               `json:"id"`
	Status     string               `json:"status"`
	TotalCents int64                `json:"total_cents"`
	Currency   string               `json:"currency"`
	CreatedAt  time.Time            `json:"created_at"`
	Items      []orderItemDetailDTO `json:"items"`
}

type orderSummaryDTO struct {
	ID         string    `json:"id"`
	Status     string    `json:"status"`
	TotalCents int64     `json:"total_cents"`
	Currency   string    `json:"currency"`
	ItemCount  int       `json:"item_count"`
	CreatedAt  time.Time `json:"created_at"`
}

type ordersQuery struct {
	Page     *int `form:"page"`
	PageSize *int `form:"page_size"`
}

func toOrderDTO(o service.Order) orderDTO {
	items := make([]orderItemDTO, 0, len(o.Items))
	for _, it := range o.Items {
		var imageURL *string
		if it.ImageURL != "" {
			imageURL = &it.ImageURL
		}
		items = append(items, orderItemDTO{
			ID:             it.ID,
			OfferID:        it.OfferID,
			ProductName:    it.ProductName,
			SellerName:     it.SellerName,
			UnitPriceCents: it.UnitPriceCents,
			Quantity:       it.Quantity,
			ImageURL:       imageURL,
		})
	}
	return orderDTO{
		ID:         o.ID,
		Status:     o.Status,
		TotalCents: o.TotalCents,
		Currency:   o.Currency,
		CreatedAt:  o.CreatedAt,
		Items:      items,
	}
}

func toOrderDetailDTO(o service.Order) orderDetailDTO {
	items := make([]orderItemDetailDTO, 0, len(o.Items))
	for _, it := range o.Items {
		keys := it.Keys
		if keys == nil {
			keys = []string{}
		}
		items = append(items, orderItemDetailDTO{
			orderItemDTO: orderItemDTO{
				ID:             it.ID,
				OfferID:        it.OfferID,
				ProductName:    it.ProductName,
				SellerName:     it.SellerName,
				UnitPriceCents: it.UnitPriceCents,
				Quantity:       it.Quantity,
			},
			Keys: keys,
		})
	}
	return orderDetailDTO{
		ID:         o.ID,
		Status:     o.Status,
		TotalCents: o.TotalCents,
		Currency:   o.Currency,
		CreatedAt:  o.CreatedAt,
		Items:      items,
	}
}

type OrdersHandler struct {
	svc    *service.OrdersService
	logger *slog.Logger
}

func NewOrdersHandler(svc *service.OrdersService, logger *slog.Logger) *OrdersHandler {
	return &OrdersHandler{svc: svc, logger: logger}
}

// Register expects a group that already enforces authentication.
func (h *OrdersHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/orders", h.listOrders)
	rg.GET("/orders/:id", h.getOrder)
}

func (h *OrdersHandler) listOrders(c *gin.Context) {
	var q ordersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		writeBindError(c)
		return
	}
	page, err := h.svc.ListOrders(c.Request.Context(), currentUserID(c), service.OrderListQuery{
		Page:     q.Page,
		PageSize: q.PageSize,
	})
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	items := make([]orderSummaryDTO, 0, len(page.Items))
	for _, o := range page.Items {
		items = append(items, orderSummaryDTO{
			ID:         o.ID,
			Status:     o.Status,
			TotalCents: o.TotalCents,
			Currency:   o.Currency,
			ItemCount:  o.ItemCount,
			CreatedAt:  o.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "page": page.Page, "page_size": page.PageSize, "total": page.Total})
}

// getOrder returns 404 for orders owned by someone else, so existence is not revealed.
func (h *OrdersHandler) getOrder(c *gin.Context) {
	order, err := h.svc.GetOrder(c.Request.Context(), currentUserID(c), c.Param("id"))
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": toOrderDetailDTO(order)})
}

type CheckoutHandler struct {
	svc    *service.CheckoutService
	logger *slog.Logger
}

func NewCheckoutHandler(svc *service.CheckoutService, logger *slog.Logger) *CheckoutHandler {
	return &CheckoutHandler{svc: svc, logger: logger}
}

type checkoutRequest struct {
	Items   []checkoutItemRequest `json:"items"`
	Payment paymentRequest        `json:"payment"`
}

type checkoutItemRequest struct {
	OfferID  string `json:"offer_id"`
	Quantity int    `json:"quantity"`
}

type paymentRequest struct {
	Method    string `json:"method"`
	CardToken string `json:"card_token"`
}

// Register expects a group that already enforces authentication.
func (h *CheckoutHandler) Register(rg *gin.RouterGroup) {
	rg.POST("/checkout", h.checkout)
}

// checkout returns 201 for a new order and 200 for a replay of the same Idempotency-Key. Responses never include key codes.
func (h *CheckoutHandler) checkout(c *gin.Context) {
	var req checkoutRequest
	if !decodeJSON(c, &req) {
		return
	}
	items := make([]service.CheckoutLine, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, service.CheckoutLine{OfferID: it.OfferID, Quantity: it.Quantity})
	}
	result, err := h.svc.Checkout(c.Request.Context(), service.CheckoutCommand{
		UserID:         currentUserID(c),
		IdempotencyKey: c.GetHeader("Idempotency-Key"),
		Items:          items,
		PaymentMethod:  req.Payment.Method,
		CardToken:      req.Payment.CardToken,
	})
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	status := http.StatusOK
	if result.Created {
		status = http.StatusCreated
	}
	c.JSON(status, gin.H{"order": toOrderDTO(result.Order)})
}
