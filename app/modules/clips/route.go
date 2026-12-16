package clips

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	cg := g.Group("/clips")
	cg.POST("/render", h.QueueRender)
	cg.GET("/source/:sourceId", h.ListBySource)
}
