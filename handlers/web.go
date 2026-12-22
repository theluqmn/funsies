// web handlers
package handlers

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"
)

type WebHandler struct {}

func WebHandlerNew() *WebHandler {
	return &WebHandler{}
}

func (h *WebHandler) RenderIndex(c *echo.Context) error {
	log.Printf("[%s] GET /", c.RealIP())

	return c.Render(http.StatusOK, "index", map[string]any{})
}
