// random quotes API
// quote(id TEXT, category TEXT, author TEXT, content TEXT)
package handlers

import (
	"net/http"
	"database/sql"

	"github.com/labstack/echo/v5"
)

type QuoteHandler struct {
	db *sql.DB
}

func QuoteHandlerNew(db *sql.DB) *QuoteHandler {
	return &QuoteHandler{
		db: db,
	}
}

type Quote struct {
	Id string `json:"id"`
	Category string `json:"category"`
	Author string `json:"author"`
	Content string `json:"content"`
}

// read from database
// func getQuote(id string, category string) []Quote {}

// GET /quotes
// returns quotes, if no amount provided in query param, defaults to return all
func (h *QuoteHandler) QuotesGet(c *echo.Context) error {
	amount, err := echo.QueryParamOr[int](c, "amount", 0)
	if err != nil || amount < 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid amount")
	}
		
	return c.String(http.StatusOK, "yay!")
}
