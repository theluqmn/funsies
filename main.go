package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"
	
	"main/handlers"

	_ "modernc.org/sqlite"
	"github.com/labstack/echo/v5"
)

// register routes into echo
func registerRoutes(db *sql.DB, e *echo.Echo) {
	// handlers
	quoteHandler := handlers.QuoteHandlerNew(db)
	
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "haiii!")
	})
	
	e.GET("/quotes", quoteHandler.QuotesGet)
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
	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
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