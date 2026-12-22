package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

func registerRoutes(e *echo.Echo) {
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "haiii!")
	})
}

func main() {
	fmt.Println("gello world!")

	// init echo
	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
	echoConfig := echo.StartConfig{
		HideBanner: true,
		HidePort: true,
		Address: ":67",
	}

	registerRoutes(e)

	// start/run server
	if err := echoConfig.Start(context.Background(), e); err != nil {
		fmt.Printf("Unexpected shut down: %v", err)
	}
}
