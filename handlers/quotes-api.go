// random quotes API
// quote(id TEXT, category TEXT, author TEXT, content TEXT)
package handlers

import (
	"database/sql"
	"net/http"
	"strings"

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

// get quotes from the database
func getQuote(db *sql.DB, id string, category string, amount int) ([]Quote, error) {
	var conditions []string
	var args []any

	// some input checks and SQL stuff
	query := `SELECT id, category, author, content FROM quote`
	
	if id != "" { 
		conditions = append(conditions, "id = ?")
		args = append(args, id)
	}
	
	if category != "" {
		conditions = append(conditions, "category = ?")
		args = append(args, category)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY RANDOM()"
	
	if amount > 0 {
		query += " LIMIT ?"
		args = append(args, amount)
	}

	// get from database
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	quotes := make([]Quote, 0)
	
	for rows.Next() {
		var q Quote
		if err := rows.Scan(&q.Id, &q.Category, &q.Author, &q.Content); err != nil {
			return nil, err
		}

		quotes = append(quotes, q)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return quotes, nil
}

// GET /quotes
// returns quotes, if no amount provided in query param, defaults to return all
func (h *QuoteHandler) QuotesGet(c *echo.Context) error {
	// verify amount
	amount, err := echo.QueryParamOr[int](c, "amount", 0)
	if err != nil || amount < 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid amount")
	}

	// run getQuote to get the uhh quotes
	id := c.QueryParam("id")
	category := c.QueryParam("category")

	quotes, err := getQuote(h.db, id, category, amount)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to fetch quotes")
	}
		
	return c.JSON(http.StatusOK, quotes)
}
