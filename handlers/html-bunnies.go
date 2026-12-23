// HTTP bunnies
package handlers

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/labstack/echo/v5"
)

type HTMLBunniesHandler struct{}

func HTMLBunniesHandlerNew() *HTMLBunniesHandler {
	return &HTMLBunniesHandler{}
}

// GET /html-bunnies/:code
// returns corresponding HTML status bunny pictures
func (h *HTMLBunniesHandler) HTMLBunnies100(c *echo.Context) error {
	supportedCodes := []string{
		"100", "101", "102", "103",
		"200", "201", "202", "203", "204", "205", "206", "207", "208", "214", "226",
	}
	httpCode := c.Param("code")

	if !slices.Contains(supportedCodes, httpCode) {
		return echo.NewHTTPError(http.StatusNotFound, "bunny not found")
	}

	return c.File(fmt.Sprintf("assets/html-bunnies/%s.png", httpCode))
}
