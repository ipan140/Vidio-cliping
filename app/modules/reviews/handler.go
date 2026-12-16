package reviews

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

type submitReviewReq struct {
	ClipID   string `json:"clip_id"`
	Decision string `json:"decision"`
	Feedback string `json:"feedback"`
}

// Submit godoc
// @Summary      Submit clip review (approve/edit/reject)
// @Tags         Reviews
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        X-Workspace-ID  header    string           true  "Workspace ID"
// @Param        body            body      submitReviewReq  true  "Review payload"
// @Success      201             {object}  response.APIResponse
// @Router       /reviews [post]
func (h *Handler) Submit(c echo.Context) error {
	var req submitReviewReq
	if err := c.Bind(&req); err != nil || req.ClipID == "" || req.Decision == "" {
		return response.Error(c, http.StatusBadRequest, "clip_id and decision are required")
	}
	wsID, _ := c.Get("workspace_id").(string)
	userID, _ := c.Get("user_id").(string)

	rev, err := h.svc.SubmitReview(wsID, req.ClipID, userID, req.Decision, req.Feedback)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}
	return response.Created(c, rev, "review submitted")
}

// ListByClip godoc
// @Summary      List reviews by clip
// @Tags         Reviews
// @Security     BearerAuth
// @Produce      json
// @Param        X-Workspace-ID  header    string  true  "Workspace ID"
// @Param        clipId          path      string  true  "Clip ID"
// @Success      200             {object}  response.APIResponse
// @Router       /reviews/clip/{clipId} [get]
func (h *Handler) ListByClip(c echo.Context) error {
	list, err := h.svc.ListByClip(c.Param("clipId"))
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list, "reviews fetched")
}
