package sources

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	sg := g.Group("/sources")
	sg.GET("", h.List)
	sg.POST("/ingest", h.Ingest)
	sg.POST("/upload", h.Upload)
	sg.GET("/:id", h.GetByID)
}
