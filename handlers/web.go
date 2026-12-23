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

// GET /
// render the index/landing page
func (h *WebHandler) RenderIndex(c *echo.Context) error {
	log.Printf("[%s] GET /", c.RealIP())

	return c.Render(http.StatusOK, "index", map[string]any{})
}

// GET /quotes
// render the Quotes API page
func (h *WebHandler) RenderQuotes(c *echo.Context) error {
	log.Printf("[%s] GET /", c.RealIP())

	return c.Render(http.StatusOK, "quotes", map[string]any{})
}
