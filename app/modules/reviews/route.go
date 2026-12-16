package reviews

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	rg := g.Group("/reviews")
	rg.POST("", h.Submit)
	rg.GET("/clip/:clipId", h.ListByClip)
}
