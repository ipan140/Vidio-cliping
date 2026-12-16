package core

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	wsGroup := g.Group("/workspaces")
	wsGroup.POST("", h.CreateWorkspace)
	wsGroup.GET("", h.ListWorkspaces)
}
