package middle

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/lzh-1625/go_process_manager/internal/app/model"
)

// DemoMiddle enables demo mode.
func DemoMiddle() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			method := ctx.Request().Method
			path := ctx.Path()
			if method == http.MethodGet || (method == http.MethodPost && (path == "/api/sessions" || path == "/api/logs/search")) {
				return next(ctx)
			} else {
				return ctx.JSON(http.StatusForbidden, model.Response[struct{}]{
					Code:    -1,
					Message: "currently in demo mode",
				})
			}
		}
	}
}
