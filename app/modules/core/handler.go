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

func (h *Handler) ListWorkspaces(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	list, err := h.svc.ListWorkspaces(userID)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "workspaces fetched")
}

type createStyleRuleReq struct {
	WorkspaceID string `json:"workspace_id"`
	RuleName    string `json:"rule_name"`
	Prompt      string `json:"prompt"`
}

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

func (h *Handler) ListPresets(c echo.Context) error {
	list, err := h.svc.ListPresets(c.Param("workspaceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "presets fetched")
}
