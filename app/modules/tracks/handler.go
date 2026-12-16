package tracks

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

// ListBySource godoc
// @Summary      List candidate clip tracks by source
// @Tags         Tracks
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        sourceId        path      string  true  "Source ID"
// @Success      200             {object}  response.APIResponse
// @Router       /tracks/source/{sourceId} [get]
func (h *Handler) ListBySource(c echo.Context) error {
	list, err := h.svc.ListBySource(c.Param("sourceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "tracks fetched")
}
