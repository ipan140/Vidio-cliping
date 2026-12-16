package auth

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

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register godoc
// @Summary      Register user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      registerReq  true  "Register payload"
// @Success      201   {object}  response.APIResponse
// @Failure      400   {object}  response.APIResponse
// @Router       /auth/register [post]
func (h *Handler) Register(c echo.Context) error {
	var req registerReq
	if err := c.Bind(&req); err != nil || req.Email == "" || req.Password == "" {
		return response.Error(c, http.StatusBadRequest, "email and password are required")
	}
	u, err := h.svc.Register(req.Email, req.Password, req.FullName)
	if err != nil {
		return response.Error(c, http.StatusConflict, err.Error())
	}
	return response.Created(c, u, "user registered")
}

// Login godoc
// @Summary      Login user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      loginReq  true  "Login payload"
// @Success      200   {object}  response.APIResponse
// @Failure      401   {object}  response.APIResponse
// @Router       /auth/login [post]
func (h *Handler) Login(c echo.Context) error {
	var req loginReq
	if err := c.Bind(&req); err != nil || req.Email == "" || req.Password == "" {
		return response.Error(c, http.StatusBadRequest, "email and password are required")
	}
	token, u, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		return response.Error(c, http.StatusUnauthorized, err.Error())
	}
	return response.OK(c, map[string]interface{}{
		"token": token,
		"user":  u,
	}, "login successful")
}

// Me godoc
// @Summary      Get current logged-in user
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.APIResponse
// @Router       /auth/me [get]
func (h *Handler) Me(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	u, err := h.svc.GetProfile(userID)
	if err != nil {
		return response.Error(c, http.StatusNotFound, "user not found")
	}
	return response.OK(c, u, "profile fetched")
}
