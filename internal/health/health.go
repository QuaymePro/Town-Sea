// Package health provides liveness and readiness probe handlers.
package health

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Liveness returns 200 if the process is alive.
func Liveness(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// Readiness returns 200 if the service can accept traffic.
// Future: check database connectivity, required dependencies.
func Readiness(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
	})
}
