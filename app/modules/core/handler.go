package core

import (
	"net/http"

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
