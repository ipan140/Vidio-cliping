package sources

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

type ingestReq struct {
	URL string `json:"url"`
}

func (h *Handler) Ingest(c echo.Context) error {
	var req ingestReq
	if err := c.Bind(&req); err != nil || req.URL == "" {
		return response.Error(c, http.StatusBadRequest, "valid url is required")
	}
	wsID, _ := c.Get("workspace_id").(string)
	src, err := h.svc.IngestURL(c.Request().Context(), wsID, req.URL)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Accepted(c, src, "video ingest queued")
}

func (h *Handler) GetByID(c echo.Context) error {
	src, err := h.svc.GetSource(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "source not found")
	}
	return response.OK(c, src, "source fetched")
}
