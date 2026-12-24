package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"time"

	"main/handlers"

	"github.com/labstack/echo/v5"
	_ "modernc.org/sqlite"
)

//go:embed web
var webFiles embed.FS

type Template struct { templates *template.Template }

// render HTML from template
func (t *Template) Render(c *echo.Context, w io.Writer, name string, data any) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

// register routes into echo
func registerRoutes(db *sql.DB, e *echo.Echo) {
	// handlers
	webHandler := handlers.WebHandlerNew()
	quoteHandler := handlers.QuoteHandlerNew(db)
	httpBunniesHandler := handlers.HTTPBunnyHandlerNew()

	// HTML routes
	e.GET("", func(c *echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/")
	})
	
	e.GET("/", webHandler.RenderIndex)
	e.GET("/quotes-api", webHandler.RenderQuotesAPIPage)
	e.GET("/http-bunnies", webHandler.RenderHTTPBunniesPage)

	// API routes
	e.Static("/assets", "assets")
	api := e.Group("/api")
	api.GET("/quotes", quoteHandler.QuotesGet)
	api.GET("/http-bunnies/:code", httpBunniesHandler.HTTPBunnies)
}

// initialisate database
func initDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", "./data/database.sqlite"))
	if err != nil {
		return nil, err
	}
	
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxIdleTime(time.Hour)

	err = db.Ping() // check if server works or nah
	if err != nil {
		return nil, err
	}

	return db, nil
} 

func main() {
	fmt.Println("gello world!")

	// init database
	db, err := initDatabase()
	if err != nil {
		fmt.Printf("Error occured during database init: %v", err)
	}

	// init echo
	renderer := &Template{ templates: template.Must(template.ParseFS(os.DirFS("web"), "*.html", "*/*.html"))}
	
	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
	e.Renderer = renderer
	echoConfig := echo.StartConfig{
		HideBanner: true,
		HidePort: true,
		Address: ":67",
	}

	registerRoutes(db, e)

	// start/run server
	if err := echoConfig.Start(context.Background(), e); err != nil {
		fmt.Printf("Unexpected shut down: %v", err)
	}
}