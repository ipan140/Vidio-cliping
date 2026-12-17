package middleware

import (
	"net/http"
	"strings"

	"clipper-backend/pkg/response"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

func RegisterGlobal(e *echo.Echo) {
	e.Use(echomw.Recover())
	e.Use(echomw.Secure())
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		// X-Workspace-ID is required by WorkspaceGuard; without it the browser
		// preflight fails and the dashboard can't reach the API cross-origin.
		AllowHeaders: []string{
			echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept,
			echo.HeaderAuthorization, "X-Workspace-ID", "X-Requested-With",
			echo.HeaderXCSRFToken,
		},
		ExposeHeaders: []string{"Content-Disposition", "Content-Length"},
	}))
	e.Use(echomw.RateLimiter(echomw.NewRateLimiterMemoryStore(rate.Limit(20))))
}

func JWTAuth(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return response.Error(c, http.StatusUnauthorized, "missing or invalid authorization header")
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			tokenStr = strings.TrimSpace(tokenStr)
			token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, echo.NewHTTPError(http.StatusUnauthorized, "unexpected signing method")
				}
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				return response.Error(c, http.StatusUnauthorized, "invalid or expired token")
			}

			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				c.Set("user_id", claims["user_id"])
				c.Set("role", claims["role"])
			}
			return next(c)
		}
	}
}

func WorkspaceGuard() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			wsID := c.Request().Header.Get("X-Workspace-ID")
			if wsID == "" {
				wsID = c.QueryParam("workspace_id")
			}
			if wsID == "" {
				return response.Error(c, http.StatusBadRequest, "X-Workspace-ID header or workspace_id query is required")
			}
			c.Set("workspace_id", wsID)
			return next(c)
		}
	}
}
