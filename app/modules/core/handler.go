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
