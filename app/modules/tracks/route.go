package tracks

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	tg := g.Group("/tracks")
	tg.GET("/source/:sourceId", h.ListBySource)
}
