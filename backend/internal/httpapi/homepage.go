package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
)

type HomepageHandler struct {
	svc    *service.HomepageService
	logger *slog.Logger
}

func NewHomepageHandler(svc *service.HomepageService, logger *slog.Logger) *HomepageHandler {
	return &HomepageHandler{svc: svc, logger: logger}
}

type bannerDTO struct {
	Title    string `json:"title"`
	ImageURL string `json:"image_url"`
	Link     string `json:"link"`
}

func (h *HomepageHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/home/blocks", h.listBlocks)
	rg.GET("/home/blocks/:key", h.getBlock)
}

func (h *HomepageHandler) listBlocks(c *gin.Context) {
	metas, err := h.svc.ListBlocks(c.Request.Context())
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}
	blocks := make([]gin.H, 0, len(metas))
	for _, m := range metas {
		blocks = append(blocks, gin.H{
			"key":      m.Key,
			"type":     m.Type,
			"title":    m.Title,
			"position": m.Position,
		})
	}
	c.JSON(http.StatusOK, gin.H{"blocks": blocks})
}

func (h *HomepageHandler) getBlock(c *gin.Context) {
	block, err := h.svc.GetBlock(c.Request.Context(), c.Param("key"))
	if err != nil {
		writeServiceError(c, h.logger, err)
		return
	}

	items := []any{}
	if block.Type == service.TypeBanner {
		for _, b := range block.Banners {
			items = append(items, bannerDTO{Title: b.Title, ImageURL: b.ImageURL, Link: b.Link})
		}
	} else {
		for _, p := range block.Products {
			items = append(items, toCardDTO(p))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"key":   block.Key,
		"type":  block.Type,
		"title": block.Title,
		"items": items,
	})
}
