package sources

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	sg := g.Group("/sources")
	sg.GET("", h.List)
	sg.POST("/ingest", h.Ingest)
	sg.POST("/batch-ingest", h.BatchIngest)
	sg.POST("/upload", h.Upload)
	sg.GET("/groups", h.ListGroups)
	sg.GET("/group/:groupId", h.ListByGroup)
	sg.PATCH("/group/:groupId", h.UpdateGroup)
	sg.DELETE("/group/:groupId", h.DeleteGroup)
	sg.GET("/:id", h.GetByID)
	sg.PATCH("/:id", h.UpdateSource)
	sg.DELETE("/:id", h.DeleteSource)
	sg.POST("/:id/retry", h.RetrySource)
}
