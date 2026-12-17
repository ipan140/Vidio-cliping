package clips

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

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
	SourceID    string `json:"source_id"`
	TrackID     string `json:"track_id"`
	Hook        string `json:"hook"`
	AspectRatio string `json:"aspect_ratio"` // 9:16, 16:9, 1:1, 4:5, 3:4, 4:3, 21:9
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
	clip, err := h.svc.QueueRender(c.Request().Context(), wsID, req.SourceID, req.TrackID, req.Hook, req.AspectRatio)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Accepted(c, clip, "clip render queued")
}

type batchRenderReq struct {
	SourceID    string   `json:"source_id"`
	TrackIDs    []string `json:"track_ids"`
	Hook        string   `json:"hook"`
	AspectRatio string   `json:"aspect_ratio"`
}

// BatchRender godoc
// @Summary      Batch queue 9:16 clip renders
// @Tags         Clips
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string          true  "Workspace ID"
// @Param        body            body      batchRenderReq  true  "Batch render payload"
// @Success      202             {object}  response.APIResponse
// @Router       /clips/batch-render [post]
func (h *Handler) BatchRender(c echo.Context) error {
	var req batchRenderReq
	if err := c.Bind(&req); err != nil || req.SourceID == "" || len(req.TrackIDs) == 0 {
		return response.Error(c, http.StatusBadRequest, "source_id and track_ids are required")
	}
	wsID, _ := c.Get("workspace_id").(string)
	var queued []RenderedClip
	for _, tid := range req.TrackIDs {
		clip, err := h.svc.QueueRender(c.Request().Context(), wsID, req.SourceID, tid, req.Hook, req.AspectRatio)
		if err == nil && clip != nil {
			queued = append(queued, *clip)
		}
	}
	return response.Accepted(c, queued, "batch clip render queued")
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

type updateClipReq struct {
	Hook          string `json:"hook"`
	DraftCopyJSON string `json:"draft_copy_json"`
}

// UpdateClip godoc
// @Summary      Edit clip hook and draft copy
// @Tags         Clips
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string         true  "Workspace ID"
// @Param        id              path      string         true  "Clip ID"
// @Param        body            body      updateClipReq  true  "Update clip payload"
// @Success      200             {object}  response.APIResponse
// @Router       /clips/{id} [patch]
func (h *Handler) UpdateClip(c echo.Context) error {
	var req updateClipReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	clip, err := h.svc.UpdateClipCopy(c.Param("id"), req.Hook, req.DraftCopyJSON)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, clip, "clip updated")
}

// UploadThumbnail godoc
// @Summary      Upload custom thumbnail for clip
// @Tags         Clips
// @Security     BearerAuth
// @Accept       mpfd
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        id              path      string  true  "Clip ID"
// @Param        file            formData  file    true  "Thumbnail image"
// @Success      200             {object}  response.APIResponse
// @Router       /clips/{id}/thumbnail [post]
func (h *Handler) UploadThumbnail(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "file is required")
	}
	src, err := file.Open()
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer src.Close()

	clipID := c.Param("id")
	_ = os.MkdirAll("./storage/thumbnails", 0o755)
	filename := clipID + filepath.Ext(file.Filename)
	dstPath := filepath.Join("./storage/thumbnails", filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}

	clip, err := h.svc.UpdateThumbnail(clipID, "/thumbnails/"+filename)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, clip, "thumbnail updated")
}
