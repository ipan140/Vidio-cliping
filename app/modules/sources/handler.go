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
	URL       string `json:"url"`
	SubLang   string `json:"sub_lang"`   // e.g. "en,id", "all", "ja"
	ClipCount int    `json:"clip_count"` // default 3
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
	src, err := h.svc.IngestURL(c.Request().Context(), wsID, req.URL, req.SubLang, req.ClipCount)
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

type batchIngestReq struct {
	GroupName string   `json:"group_name"`
	URLs      []string `json:"urls"`
}

// BatchIngest godoc
// @Summary      Batch ingest multiple video URLs as a group
// @Tags         Sources
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string          true  "Workspace ID"
// @Param        body            body      batchIngestReq  true  "Batch ingest payload"
// @Success      202             {object}  response.APIResponse
// @Router       /sources/batch-ingest [post]
func (h *Handler) BatchIngest(c echo.Context) error {
	var req batchIngestReq
	if err := c.Bind(&req); err != nil || len(req.URLs) == 0 {
		return response.Error(c, http.StatusBadRequest, "urls array is required")
	}
	wsID, _ := c.Get("workspace_id").(string)
	groupID, items, err := h.svc.BatchIngestURLs(c.Request().Context(), wsID, req.GroupName, req.URLs)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Accepted(c, map[string]interface{}{
		"group_id":   groupID,
		"group_name": req.GroupName,
		"sources":    items,
	}, "batch video ingest queued")
}

// ListByGroup godoc
// @Summary      List video sources by group ID
// @Tags         Sources
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        groupId         path      string  true  "Group ID"
// @Success      200             {object}  response.APIResponse
// @Router       /sources/group/{groupId} [get]
func (h *Handler) ListByGroup(c echo.Context) error {
	list, err := h.svc.ListByGroup(c.Param("groupId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "group sources fetched")
}

// ListGroups godoc
// @Summary      List video groups in workspace
// @Tags         Sources
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Success      200             {object}  response.APIResponse
// @Router       /sources/groups [get]
func (h *Handler) ListGroups(c echo.Context) error {
	wsID, _ := c.Get("workspace_id").(string)
	list, err := h.svc.ListGroups(wsID)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "video groups fetched")
}

type updateGroupReq struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// UpdateGroup godoc
// @Summary      Edit video group (name/status)
// @Tags         Sources
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string          true  "Workspace ID"
// @Param        groupId         path      string          true  "Group ID"
// @Param        body            body      updateGroupReq  true  "Update group payload"
// @Success      200             {object}  response.APIResponse
// @Router       /sources/group/{groupId} [patch]
func (h *Handler) UpdateGroup(c echo.Context) error {
	var req updateGroupReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	g, err := h.svc.UpdateGroup(c.Param("groupId"), req.Name, req.Status)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, g, "video group updated")
}

// DeleteSource godoc
// @Summary      Delete a video source
// @Tags         Sources
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        id              path      string  true  "Source ID"
// @Success      200             {object}  response.APIResponse
// @Router       /sources/{id} [delete]
func (h *Handler) DeleteSource(c echo.Context) error {
	if err := h.svc.DeleteSource(c.Param("id")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "video source deleted")
}

// DeleteGroup godoc
// @Summary      Delete a video group and its sources
// @Tags         Sources
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        groupId         path      string  true  "Group ID"
// @Success      200             {object}  response.APIResponse
// @Router       /sources/group/{groupId} [delete]
func (h *Handler) DeleteGroup(c echo.Context) error {
	if err := h.svc.DeleteGroup(c.Param("groupId")); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, nil, "video group deleted")
}

// RetrySource godoc
// @Summary      Retry failed video source ingest
// @Tags         Sources
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        id              path      string  true  "Source ID"
// @Success      202             {object}  response.APIResponse
// @Router       /sources/{id}/retry [post]
func (h *Handler) RetrySource(c echo.Context) error {
	wsID, _ := c.Get("workspace_id").(string)
	src, err := h.svc.RetrySource(c.Request().Context(), wsID, c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.Accepted(c, src, "video source retry queued")
}

type updateSourceReq struct {
	Title   string `json:"title"`
	SubLang string `json:"sub_lang"` // e.g. "en,id", "all", "ja"
}

// UpdateSource godoc
// @Summary      Edit video source (title / sub_lang)
// @Tags         Sources
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string           true  "Workspace ID"
// @Param        id              path      string           true  "Source ID"
// @Param        body            body      updateSourceReq  true  "Update source payload"
// @Success      200             {object}  response.APIResponse
// @Router       /sources/{id} [patch]
func (h *Handler) UpdateSource(c echo.Context) error {
	var req updateSourceReq
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid payload")
	}
	src, err := h.svc.UpdateSource(c.Param("id"), req.Title, req.SubLang)
	if err != nil {
		return response.Error(c, http.StatusNotFound, err.Error())
	}
	return response.OK(c, src, "video source updated")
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
