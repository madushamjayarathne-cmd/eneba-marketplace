package httpapi

import (
	"log/slog"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
)

type CatalogHandler struct {
	svc    *service.CatalogService
	logger *slog.Logger
}

func NewCatalogHandler(svc *service.CatalogService, logger *slog.Logger) *CatalogHandler {
	return &CatalogHandler{svc: svc, logger: logger}
}

type platformDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type regionDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type productCardDTO struct {
	ID            string       `json:"id"`
	Slug          string       `json:"slug"`
	Name          string       `json:"name"`
	Kind          string       `json:"kind"`
	Platform      *platformDTO `json:"platform"`
	Region        *regionDTO   `json:"region"`
	ImageURL      *string      `json:"image_url"`
	MSRPCents     *int64       `json:"msrp_cents"`
	MinPriceCents int64        `json:"min_price_cents"`
	Currency      string       `json:"currency"`
	OffersCount   int          `json:"offers_count"`
}

type productDetailDTO struct {
	productCardDTO
	Description string `json:"description"`
}

type offerDTO struct {
	ID         string    `json:"id"`
	Seller     sellerDTO `json:"seller"`
	PriceCents int64     `json:"price_cents"`
	Currency   string    `json:"currency"`
	InStock    bool      `json:"in_stock"`
}

type sellerDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type productListQuery struct {
	Platform *string `form:"platform"`
	Region   *string `form:"region"`
	Kind     *string `form:"kind"`
	MinPrice *int64  `form:"min_price"`
	MaxPrice *int64  `form:"max_price"`
	Q        *string `form:"q"`
	Sort     *string `form:"sort"`
	Page     *int    `form:"page"`
	PageSize *int    `form:"page_size"`
}

type searchQuery struct {
	Q     string `form:"q"`
	Limit *int   `form:"limit"`
}

type offersQuery struct {
	Sort *string `form:"sort"`
}

func (h *CatalogHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/platforms", h.listPlatforms)
	rg.GET("/regions", h.listRegions)
	rg.GET("/products", h.listProducts)
	rg.GET("/products/:slug", h.getProduct)
	rg.GET("/products/:slug/offers", h.listOffers)
	rg.GET("/search", h.search)
}

func (h *CatalogHandler) listPlatforms(c *gin.Context) {
	platforms, err := h.svc.ListPlatforms(c.Request.Context())
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	out := make([]platformDTO, 0, len(platforms))
	for _, p := range platforms {
		out = append(out, platformDTO{Code: p.Code, Name: p.Name})
	}
	c.JSON(http.StatusOK, gin.H{"platforms": out})
}

func (h *CatalogHandler) listRegions(c *gin.Context) {
	regions, err := h.svc.ListRegions(c.Request.Context())
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	out := make([]regionDTO, 0, len(regions))
	for _, r := range regions {
		out = append(out, regionDTO{Code: r.Code, Name: r.Name})
	}
	c.JSON(http.StatusOK, gin.H{"regions": out})
}

func (h *CatalogHandler) listProducts(c *gin.Context) {
	var q productListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		writeBindError(c)
		return
	}
	page, err := h.svc.ListProducts(c.Request.Context(), service.ProductFilter{
		Platform:      q.Platform,
		Region:        q.Region,
		Kind:          q.Kind,
		MinPriceCents: q.MinPrice,
		MaxPriceCents: q.MaxPrice,
		Query:         q.Q,
		Sort:          q.Sort,
		Page:          q.Page,
		PageSize:      q.PageSize,
	})
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	items := make([]productCardDTO, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, toCardDTO(p))
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"page":      page.Page,
		"page_size": page.PageSize,
		"total":     page.Total,
	})
}

func (h *CatalogHandler) getProduct(c *gin.Context) {
	detail, err := h.svc.GetProduct(c.Request.Context(), c.Param("slug"))
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"product": productDetailDTO{
		productCardDTO: toCardDTO(detail.ProductSummary),
		Description:    detail.Description,
	}})
}

func (h *CatalogHandler) listOffers(c *gin.Context) {
	var q offersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		writeBindError(c)
		return
	}
	offers, err := h.svc.ListOffers(c.Request.Context(), c.Param("slug"), q.Sort)
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	out := make([]offerDTO, 0, len(offers))
	for _, o := range offers {
		out = append(out, offerDTO{
			ID:         o.ID,
			Seller:     sellerDTO{ID: o.SellerID, Name: o.SellerName},
			PriceCents: o.PriceCents,
			Currency:   o.Currency,
			InStock:    o.InStock,
		})
	}
	c.JSON(http.StatusOK, gin.H{"offers": out})
}

func (h *CatalogHandler) search(c *gin.Context) {
	var q searchQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		writeBindError(c)
		return
	}
	hits, err := h.svc.Search(c.Request.Context(), q.Q, q.Limit)
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	suggestions := make([]gin.H, 0, len(hits))
	for _, hit := range hits {
		suggestions = append(suggestions, gin.H{
			"slug":  hit.Slug,
			"name":  hit.Name,
			"score": math.Round(hit.Score*1000) / 1000,
		})
	}
	c.JSON(http.StatusOK, gin.H{"suggestions": suggestions})
}

func toCardDTO(p service.ProductSummary) productCardDTO {
	dto := productCardDTO{
		ID:            p.ID,
		Slug:          p.Slug,
		Name:          p.Name,
		Kind:          p.Kind,
		ImageURL:      p.ImageURL,
		MSRPCents:     p.MSRPCents,
		MinPriceCents: p.MinPriceCents,
		Currency:      p.Currency,
		OffersCount:   p.OffersCount,
	}
	if p.Platform != nil {
		dto.Platform = &platformDTO{Code: p.Platform.Code, Name: p.Platform.Name}
	}
	if p.Region != nil {
		dto.Region = &regionDTO{Code: p.Region.Code, Name: p.Region.Name}
	}
	return dto
}
