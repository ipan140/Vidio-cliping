package core

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	wsGroup := g.Group("/workspaces")
	wsGroup.POST("", h.CreateWorkspace)
	wsGroup.GET("", h.ListWorkspaces)
	wsGroup.PATCH("/:id", h.UpdateWorkspace)
	wsGroup.DELETE("/:id", h.DeleteWorkspace)

	g.POST("/style-rules", h.CreateStyleRule)
	g.GET("/style-rules/:workspaceId", h.ListStyleRules)
	g.PATCH("/style-rules/:id", h.UpdateStyleRule)
	g.DELETE("/style-rules/:id", h.DeleteStyleRule)

	g.POST("/presets", h.CreatePreset)
	g.GET("/presets/:workspaceId", h.ListPresets)
	g.PATCH("/presets/:id", h.UpdatePreset)
	g.POST("/presets/:id/activate", h.ActivatePreset)
	g.DELETE("/presets/:id", h.DeletePreset)

	g.GET("/dashboard/summary/:workspaceId", h.DashboardSummary)

	g.GET("/notifications", h.ListNotifications)
	g.PATCH("/notifications/:id/read", h.MarkNotificationRead)

	g.GET("/languages", h.ListLanguages)
	g.POST("/languages", h.CreateLanguage)
	g.PATCH("/languages/:id", h.UpdateLanguage)
	g.DELETE("/languages/:id", h.DeleteLanguage)

	g.GET("/ai-config/:workspaceId", h.GetAIConfig)
	g.PUT("/ai-config/:workspaceId", h.SaveAIConfig)
	g.GET("/ai-configs/:workspaceId", h.ListAIConfigs)
	g.POST("/ai-configs/:workspaceId", h.CreateAIConfig)
	g.POST("/ai-configs/:id/activate", h.ActivateAIConfig)
	g.DELETE("/ai-configs/:id", h.DeleteAIConfig)
	g.GET("/branding/:workspaceId", h.GetBranding)
	g.PUT("/branding/:workspaceId", h.SaveBranding)
	g.POST("/branding/:workspaceId/logo", h.UploadBrandingLogo)
	g.GET("/branding/:workspaceId/logo", h.GetBrandingLogo)
	g.GET("/brandings/:workspaceId", h.ListBrandings)
	g.POST("/brandings/:workspaceId", h.CreateBranding)
	g.POST("/brandings/:id/activate", h.ActivateBranding)
	g.POST("/brandings/:id/logo", h.UploadBrandingLogoByID)
	g.DELETE("/brandings/:id", h.DeleteBranding)
}
