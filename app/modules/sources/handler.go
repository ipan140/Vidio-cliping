package sources

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"clipper-backend/pkg/response"

	"github.com/google/uuid"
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

// Ingest godoc
// @Summary      Ingest video from URL
// @Tags         Sources
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string     true  "Workspace ID"
// @Param        body            body      ingestReq  true  "Source URL payload"
// @Success      202             {object}  response.APIResponse
// @Router       /sources/ingest [post]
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

// GetByID godoc
// @Summary      Get video source by ID
// @Tags         Sources
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        id              path      string  true  "Source ID"
// @Success      200             {object}  response.APIResponse
// @Router       /sources/{id} [get]
func (h *Handler) GetByID(c echo.Context) error {
	src, err := h.svc.GetSource(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "source not found")
	}
	return response.OK(c, src, "source fetched")
}

// List godoc
// @Summary      List video sources in workspace
// @Tags         Sources
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Success      200             {object}  response.APIResponse
// @Router       /sources [get]
func (h *Handler) List(c echo.Context) error {
	wsID, _ := c.Get("workspace_id").(string)
	list, err := h.svc.ListSources(wsID)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "sources fetched")
}

// Upload godoc
// @Summary      Upload local video file
// @Tags         Sources
// @Security     BearerAuth
// @Accept       mpfd
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        file            formData  file    true  "Video file"
// @Success      202             {object}  response.APIResponse
// @Router       /sources/upload [post]
func (h *Handler) Upload(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "file is required")
	}
	srcFile, err := file.Open()
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer srcFile.Close()

	_ = os.MkdirAll("./storage/raw", 0o755)
	dstPath := filepath.Join("./storage/raw", uuid.New().String()+filepath.Ext(file.Filename))
	dst, err := os.Create(dstPath)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	defer dst.Close()
	if _, err := io.Copy(dst, srcFile); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}

	wsID, _ := c.Get("workspace_id").(string)
	src, err := h.svc.IngestLocalFile(c.Request().Context(), wsID, dstPath, file.Filename)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Accepted(c, src, "local video uploaded and queued for track finding")
}
