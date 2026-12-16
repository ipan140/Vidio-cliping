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

// QueueRender godoc
// @Summary      Queue 9:16 clip render
// @Tags         Clips
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string     true  "Workspace ID"
// @Param        body            body      renderReq  true  "Render payload"
// @Success      202             {object}  response.APIResponse
// @Router       /clips/render [post]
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

// ListBySource godoc
// @Summary      List rendered clips by source
// @Tags         Clips
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        sourceId        path      string  true  "Source ID"
// @Success      200             {object}  response.APIResponse
// @Router       /clips/source/{sourceId} [get]
func (h *Handler) ListBySource(c echo.Context) error {
	list, err := h.svc.ListBySource(c.Param("sourceId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "clips fetched")
}

// DownloadVideo godoc
// @Summary      Stream or download rendered 9:16 video
// @Tags         Clips
// @Security     BearerAuth
// @Produce      octet-stream
// @Param        X-Workspace-ID  header  string  true  "Workspace ID"
// @Param        id              path    string  true  "Clip ID"
// @Success      200             {file}  file
// @Router       /clips/{id}/video [get]
func (h *Handler) DownloadVideo(c echo.Context) error {
	clip, err := h.svc.GetClip(c.Param("id"))
	if err != nil || clip.VideoPath == "" {
		return response.Error(c, http.StatusNotFound, "clip video not found")
	}
	return c.File(clip.VideoPath)
}

// DownloadSRT godoc
// @Summary      Download clip .srt subtitle
// @Tags         Clips
// @Security     BearerAuth
// @Produce      octet-stream
// @Param        X-Workspace-ID  header  string  true  "Workspace ID"
// @Param        id              path    string  true  "Clip ID"
// @Success      200             {file}  file
// @Router       /clips/{id}/srt [get]
func (h *Handler) DownloadSRT(c echo.Context) error {
	clip, err := h.svc.GetClip(c.Param("id"))
	if err != nil || clip.SRTPath == "" {
		return response.Error(c, http.StatusNotFound, "clip subtitle not found")
	}
	return c.Attachment(clip.SRTPath, clip.ID.String()+".srt")
}
