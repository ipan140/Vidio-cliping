package clips

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	cg := g.Group("/clips")
	cg.POST("/render", h.QueueRender)
	cg.POST("/batch-render", h.BatchRender)
	cg.GET("/source/:sourceId", h.ListBySource)
	cg.GET("/:id/video", h.DownloadVideo)
	cg.GET("/:id/srt", h.DownloadSRT)
	cg.PATCH("/:id", h.UpdateClip)
	cg.POST("/:id/thumbnail", h.UploadThumbnail)
}
