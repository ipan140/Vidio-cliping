package clips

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

type renderReq struct {
	SourceID string `json:"source_id"`
	TrackID  string `json:"track_id"`
	Hook     string `json:"hook"`
}

func (h *Handler) QueueRender(c echo.Context) error {
	var req renderReq
	if err := c.Bind(&req); err != nil || req.SourceID == "" || req.TrackID == "" {
		return response.Error(c, http.StatusBadRequest, "source_id and track_id are required")
	}
	wsID, _ := c.Get("workspace_id").(string)
	clip, err := h.svc.QueueRender(c.Request().Context(), wsID, req.SourceID, req.TrackID, req.Hook)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Accepted(c, clip, "clip render queued")
}

func (h *Handler) ListBySource(c echo.Context) error {
	list, err := h.svc.ListBySource(c.Param("sourceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "clips fetched")
}

func (h *Handler) DownloadVideo(c echo.Context) error {
	clip, err := h.svc.GetClip(c.Param("id"))
	if err != nil || clip.VideoPath == "" {
		return response.Error(c, http.StatusNotFound, "clip video not found")
	}
	return c.File(clip.VideoPath)
}

func (h *Handler) DownloadSRT(c echo.Context) error {
	clip, err := h.svc.GetClip(c.Param("id"))
	if err != nil || clip.SRTPath == "" {
		return response.Error(c, http.StatusNotFound, "clip subtitle not found")
	}
	return c.Attachment(clip.SRTPath, clip.ID.String()+".srt")
}
