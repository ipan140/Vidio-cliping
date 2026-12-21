package core

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"clipper-backend/pkg/crypto"
	"clipper-backend/pkg/response"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createWorkspaceReq struct {
	Name string `json:"name"`
}

// CreateWorkspace godoc
// @Summary      Create workspace
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      createWorkspaceReq  true  "Workspace payload"
// @Success      201   {object}  response.APIResponse
// @Router       /workspaces [post]
func (h *Handler) CreateWorkspace(c echo.Context) error {
	var req createWorkspaceReq
	if err := c.Bind(&req); err != nil || req.Name == "" {
		return response.Error(c, http.StatusBadRequest, "workspace name is required")
	}
	userID, _ := c.Get("user_id").(string)
	w, err := h.svc.CreateWorkspace(userID, req.Name)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.Created(c, w, "workspace created")
}

// ListWorkspaces godoc
// @Summary      List user workspaces
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.APIResponse
// @Router       /workspaces [get]
func (h *Handler) ListWorkspaces(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	list, err := h.svc.ListWorkspaces(userID)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "workspaces fetched")
}

// UpdateWorkspace godoc
// @Summary      Edit workspace name
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string              true  "Workspace ID"
// @Param        body  body      createWorkspaceReq  true  "Workspace payload"
// @Success      200   {object}  response.APIResponse
// @Router       /workspaces/{id} [patch]
func (h *Handler) UpdateWorkspace(c echo.Context) error {
	var req createWorkspaceReq
	if err := c.Bind(&req); err != nil || req.Name == "" {
		return response.Error(c, http.StatusBadRequest, "workspace name is required")
	}
	userID, _ := c.Get("user_id").(string)
	w, err := h.svc.UpdateWorkspace(c.Param("id"), userID, req.Name)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, w, "workspace updated")
}

// DeleteWorkspace godoc
// @Summary      Delete workspace
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Workspace ID"
// @Success      200  {object}  response.APIResponse
// @Router       /workspaces/{id} [delete]
func (h *Handler) DeleteWorkspace(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	if err := h.svc.DeleteWorkspace(c.Param("id"), userID); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "workspace deleted")
}

type createStyleRuleReq struct {
	WorkspaceID string `json:"workspace_id"`
	RuleName    string `json:"rule_name"`
	Prompt      string `json:"prompt"`
}

// CreateStyleRule godoc
// @Summary      Create style rule
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      createStyleRuleReq  true  "Style rule payload"
// @Success      201   {object}  response.APIResponse
// @Router       /style-rules [post]
func (h *Handler) CreateStyleRule(c echo.Context) error {
	var req createStyleRuleReq
	if err := c.Bind(&req); err != nil || req.WorkspaceID == "" || req.RuleName == "" || req.Prompt == "" {
		return response.Error(c, http.StatusBadRequest, "workspace_id, rule_name, and prompt are required")
	}
	rule, err := h.svc.CreateStyleRule(req.WorkspaceID, req.RuleName, req.Prompt)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Created(c, rule, "style rule created")
}

// ListStyleRules godoc
// @Summary      List active style rules
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /style-rules/{workspaceId} [get]
func (h *Handler) ListStyleRules(c echo.Context) error {
	list, err := h.svc.ListStyleRules(c.Param("workspaceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "style rules fetched")
}

type createPresetReq struct {
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	AspectRatio string `json:"aspect_ratio"`
	BurnSub     bool   `json:"burn_sub"`
	MinSec      int    `json:"min_sec"`
	MaxSec      int    `json:"max_sec"`
}

// CreatePreset godoc
// @Summary      Create render preset
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      createPresetReq  true  "Preset payload"
// @Success      201   {object}  response.APIResponse
// @Router       /presets [post]
func (h *Handler) CreatePreset(c echo.Context) error {
	var req createPresetReq
	if err := c.Bind(&req); err != nil || req.WorkspaceID == "" || req.Name == "" {
		return response.Error(c, http.StatusBadRequest, "workspace_id and name are required")
	}
	p, err := h.svc.CreatePreset(req.WorkspaceID, req.Name, req.AspectRatio, req.BurnSub, req.MinSec, req.MaxSec)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Created(c, p, "preset created")
}

// ListPresets godoc
// @Summary      List workspace presets
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /presets/{workspaceId} [get]
func (h *Handler) ListPresets(c echo.Context) error {
	list, err := h.svc.ListPresets(c.Param("workspaceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "presets fetched")
}

// UpdatePreset godoc
// @Summary      Update a render preset
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string     true  "Preset ID"
// @Param        body  body      presetReq  true  "Preset"
// @Success      200   {object}  response.APIResponse
// @Router       /presets/{id} [patch]
func (h *Handler) UpdatePreset(c echo.Context) error {
	var req createPresetReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	p, err := h.svc.UpdatePreset(c.Param("id"), req.Name, req.AspectRatio, req.BurnSub, req.MinSec, req.MaxSec)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, p, "preset updated")
}

// DeletePreset godoc
// @Summary      Delete a render preset
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Preset ID"
// @Success      200  {object}  response.APIResponse
// @Router       /presets/{id} [delete]
func (h *Handler) DeletePreset(c echo.Context) error {
	if err := h.svc.DeletePreset(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "preset deleted")
}

// ActivatePreset godoc
// @Summary      Activate a render preset
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Preset ID"
// @Success      200  {object}  response.APIResponse
// @Router       /presets/{id}/activate [post]
func (h *Handler) ActivatePreset(c echo.Context) error {
	if err := h.svc.ActivatePreset(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "preset activated")
}

// UpdateStyleRule godoc
// @Summary      Update a style rule
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string        true  "Style Rule ID"
// @Param        body  body      styleRuleReq  true  "Style Rule"
// @Success      200   {object}  response.APIResponse
// @Router       /style-rules/{id} [patch]
func (h *Handler) UpdateStyleRule(c echo.Context) error {
	var req createStyleRuleReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	rule, err := h.svc.UpdateStyleRule(c.Param("id"), req.RuleName, req.Prompt)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, rule, "style rule updated")
}

// DeleteStyleRule godoc
// @Summary      Delete a style rule
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Style Rule ID"
// @Success      200  {object}  response.APIResponse
// @Router       /style-rules/{id} [delete]
func (h *Handler) DeleteStyleRule(c echo.Context) error {
	if err := h.svc.DeleteStyleRule(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "style rule deleted")
}

type languageReq struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

// ListLanguages godoc
// @Summary      List languages in workspace
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /languages/{workspaceId} [get]
func (h *Handler) ListLanguages(c echo.Context) error {
	list, err := h.svc.ListLanguages()
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "languages fetched")
}

// CreateLanguage godoc
// @Summary      Create a language
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      langReq  true  "Language"
// @Success      200   {object}  response.APIResponse
// @Router       /languages [post]
func (h *Handler) CreateLanguage(c echo.Context) error {
	var req languageReq
	if err := c.Bind(&req); err != nil || req.Code == "" || req.Label == "" {
		return response.Error(c, http.StatusBadRequest, "code and label are required")
	}
	l, err := h.svc.CreateLanguage(req.Code, req.Label)
	if err != nil {
		return response.Error(c, http.StatusConflict, err.Error())
	}
	return response.Created(c, l, "language created")
}

// UpdateLanguage godoc
// @Summary      Update a language
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string   true  "Language ID"
// @Param        body  body      langReq  true  "Language"
// @Success      200   {object}  response.APIResponse
// @Router       /languages/{id} [patch]
func (h *Handler) UpdateLanguage(c echo.Context) error {
	var req languageReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	l, err := h.svc.UpdateLanguage(c.Param("id"), req.Code, req.Label)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, l, "language updated")
}

// DeleteLanguage godoc
// @Summary      Delete a language
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Language ID"
// @Success      200  {object}  response.APIResponse
// @Router       /languages/{id} [delete]
func (h *Handler) DeleteLanguage(c echo.Context) error {
	if err := h.svc.DeleteLanguage(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "language deleted")
}

type aiConfigReq struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	APIKey   string `json:"api_key"`
	BaseURL  string `json:"base_url"`
}

// GetAIConfig godoc
// @Summary      Get active AI config in workspace
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /ai-config/{workspaceId} [get]
func (h *Handler) GetAIConfig(c echo.Context) error {
	cfg, err := h.svc.GetAIConfig(c.Param("workspaceId"))
	if err != nil {
		return response.OK(c, map[string]string{"provider": "none", "model": "", "api_key": "", "base_url": ""}, "default ai config")
	}
	cfg.APIKey = crypto.MaskSecret(cfg.APIKey)
	return response.OK(c, cfg, "ai config fetched")
}

// SaveAIConfig godoc
// @Summary      Save AI config in workspace
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        workspaceId  path      string       true  "Workspace ID"
// @Param        body         body      aiConfigReq  true  "AI Config"
// @Success      200          {object}  response.APIResponse
// @Router       /ai-config/{workspaceId} [put]
func (h *Handler) SaveAIConfig(c echo.Context) error {
	var req aiConfigReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	if strings.Contains(req.APIKey, "••••") {
		if existing, err := h.svc.GetAIConfig(c.Param("workspaceId")); err == nil {
			req.APIKey = existing.APIKey
		}
	}
	cfg, err := h.svc.SaveAIConfig(c.Param("workspaceId"), req.Provider, req.Model, req.APIKey, req.BaseURL)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	cfg.APIKey = crypto.MaskSecret(cfg.APIKey)
	return response.OK(c, cfg, "ai config saved")
}

// ListAIConfigs godoc
// @Summary      List AI provider configs in workspace
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /ai-configs/{workspaceId} [get]
func (h *Handler) ListAIConfigs(c echo.Context) error {
	list, err := h.svc.ListAIConfigs(c.Param("workspaceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	for i := range list {
		list[i].APIKey = crypto.MaskSecret(list[i].APIKey)
	}
	return response.OK(c, list, "ai configs fetched")
}

// CreateAIConfig godoc
// @Summary      Create AI provider config
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        workspaceId  path      string       true  "Workspace ID"
// @Param        body         body      aiConfigReq  true  "AI Config"
// @Success      200          {object}  response.APIResponse
// @Router       /ai-configs/{workspaceId} [post]
func (h *Handler) CreateAIConfig(c echo.Context) error {
	var req aiConfigReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	cfg, err := h.svc.CreateAIConfig(c.Param("workspaceId"), req.Provider, req.Model, req.APIKey, req.BaseURL)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	cfg.APIKey = crypto.MaskSecret(cfg.APIKey)
	return response.OK(c, cfg, "ai config created")
}

// ActivateAIConfig godoc
// @Summary      Activate an AI provider config
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "AI Config ID"
// @Success      200  {object}  response.APIResponse
// @Router       /ai-configs/{id}/activate [post]
func (h *Handler) ActivateAIConfig(c echo.Context) error {
	if err := h.svc.ActivateAIConfig(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "ai config activated")
}

// DeleteAIConfig godoc
// @Summary      Delete an AI provider config
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "AI Config ID"
// @Success      200  {object}  response.APIResponse
// @Router       /ai-configs/{id} [delete]
func (h *Handler) DeleteAIConfig(c echo.Context) error {
	if err := h.svc.DeleteAIConfig(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "ai config deleted")
}

type brandingReq struct {
	Enabled       bool   `json:"enabled"`
	WatermarkText string `json:"watermark_text"`
}

// GetBranding godoc
// @Summary      Get workspace branding/watermark config
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /branding/{workspaceId} [get]
func (h *Handler) GetBranding(c echo.Context) error {
	b, err := h.svc.GetBranding(c.Param("workspaceId"))
	if err != nil {
		return response.OK(c, map[string]interface{}{"enabled": false, "watermark_text": "", "logo_path": ""}, "default branding")
	}
	return response.OK(c, b, "branding fetched")
}

// SaveBranding godoc
// @Summary      Save workspace branding/watermark config
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        workspaceId  path      string       true  "Workspace ID"
// @Param        body         body      brandingReq  true  "Branding"
// @Success      200          {object}  response.APIResponse
// @Router       /branding/{workspaceId} [put]
func (h *Handler) SaveBranding(c echo.Context) error {
	var req brandingReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	b, err := h.svc.SaveBranding(c.Param("workspaceId"), req.Enabled, req.WatermarkText, "")
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.OK(c, b, "branding saved")
}

// UploadBrandingLogo godoc
// @Summary      Upload workspace branding logo image
// @Tags         Core
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Param        file         formData  file    true  "Logo image (PNG/JPG)"
// @Success      200          {object}  response.APIResponse
// @Router       /branding/{workspaceId}/logo [post]
func (h *Handler) UploadBrandingLogo(c echo.Context) error {
	wsID := c.Param("workspaceId")
	fh, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "file logo wajib diunggah")
	}
	src, err := fh.Open()
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer src.Close()

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
		ext = ".png"
	}
	dir := filepath.Join("storage", "branding")
	_ = os.MkdirAll(dir, 0o755)
	dstPath := filepath.Join(dir, wsID+ext)
	dst, err := os.Create(dstPath)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}

	existing, _ := h.svc.GetBranding(wsID)
	enabled := true
	text := ""
	if existing != nil {
		enabled = existing.Enabled
		text = existing.WatermarkText
	}
	b, err := h.svc.SaveBranding(wsID, enabled, text, dstPath)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, b, "logo uploaded")
}

// GetBrandingLogo godoc
// @Summary      Get workspace branding logo image
// @Tags         Core
// @Security     BearerAuth
// @Produce      image/png
// @Param        workspaceId  path  string  true  "Workspace ID"
// @Success      200          {file}  binary
// @Router       /branding/{workspaceId}/logo [get]
func (h *Handler) GetBrandingLogo(c echo.Context) error {
	b, err := h.svc.GetBranding(c.Param("workspaceId"))
	if err != nil || b.LogoPath == "" {
		return response.Error(c, http.StatusNotFound, "logo belum diunggah")
	}
	return c.File(b.LogoPath)
}

// ListBrandings godoc
// @Summary      List branding profiles in workspace
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /brandings/{workspaceId} [get]
func (h *Handler) ListBrandings(c echo.Context) error {
	list, err := h.svc.ListBrandings(c.Param("workspaceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "brandings fetched")
}

// CreateBranding godoc
// @Summary      Create a branding profile
// @Tags         Core
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        workspaceId  path      string       true  "Workspace ID"
// @Param        body         body      brandingReq  true  "Branding"
// @Success      200          {object}  response.APIResponse
// @Router       /brandings/{workspaceId} [post]
func (h *Handler) CreateBranding(c echo.Context) error {
	var req brandingReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	b, err := h.svc.CreateBranding(c.Param("workspaceId"), req.WatermarkText, "")
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.OK(c, b, "branding created")
}

// ActivateBranding godoc
// @Summary      Activate a branding profile
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Branding ID"
// @Success      200  {object}  response.APIResponse
// @Router       /brandings/{id}/activate [post]
func (h *Handler) ActivateBranding(c echo.Context) error {
	if err := h.svc.ActivateBranding(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "branding activated")
}

// DeleteBranding godoc
// @Summary      Delete a branding profile
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Branding ID"
// @Success      200  {object}  response.APIResponse
// @Router       /brandings/{id} [delete]
func (h *Handler) DeleteBranding(c echo.Context) error {
	if err := h.svc.DeleteBranding(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "branding deleted")
}

// UploadBrandingLogoByID godoc
// @Summary      Upload logo image for a specific branding profile
// @Tags         Core
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        id    path      string  true  "Branding ID"
// @Param        file  formData  file    true  "Logo image (PNG/JPG/WEBP)"
// @Success      200   {object}  response.APIResponse
// @Router       /brandings/{id}/logo [post]
func (h *Handler) UploadBrandingLogoByID(c echo.Context) error {
	id := c.Param("id")
	fh, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "file logo wajib diunggah")
	}
	src, err := fh.Open()
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer src.Close()

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
		ext = ".png"
	}
	dir := filepath.Join("storage", "branding")
	_ = os.MkdirAll(dir, 0o755)
	dstPath := filepath.Join(dir, id+ext)
	dst, err := os.Create(dstPath)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	if err := h.svc.UpdateBrandingLogo(id, dstPath); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, map[string]string{"logo_path": dstPath}, "logo uploaded")
}

// DashboardSummary godoc
// @Summary      Get workspace dashboard summary
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        workspaceId  path      string  true  "Workspace ID"
// @Success      200          {object}  response.APIResponse
// @Router       /dashboard/summary/{workspaceId} [get]
func (h *Handler) DashboardSummary(c echo.Context) error {
	summary, err := h.svc.GetDashboardSummary(c.Param("workspaceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, summary, "dashboard summary fetched")
}

// ListNotifications godoc
// @Summary      List user notifications
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.APIResponse
// @Router       /notifications [get]
func (h *Handler) ListNotifications(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	list, err := h.svc.ListNotifications(userID)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "notifications fetched")
}

// MarkNotificationRead godoc
// @Summary      Mark notification as read
// @Tags         Core
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Notification ID"
// @Success      200  {object}  response.APIResponse
// @Router       /notifications/{id}/read [patch]
func (h *Handler) MarkNotificationRead(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	if err := h.svc.MarkNotificationRead(c.Param("id"), userID); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "notification marked as read")
}
