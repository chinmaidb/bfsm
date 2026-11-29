package httpapi

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

const (
	defaultLogPageSize = 50
	maxLogPageSize     = 100
	maxLogPageOffset   = 10_000_000
)

func (a *API) listLogs(c *echo.Context) error {
	limit, err := parseLogPageValue(c.QueryParam("limit"), defaultLogPageSize, 1, maxLogPageSize, "limit")
	if err != nil {
		return err
	}
	offset, err := parseLogPageValue(c.QueryParam("offset"), 0, 0, maxLogPageOffset, "offset")
	if err != nil {
		return err
	}
	page, err := a.logStore.List(c.Request().Context(), limit, offset)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, page)
}

func (a *API) truncateLogs(c *echo.Context) error {
	if err := a.logStore.Truncate(c.Request().Context()); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func parseLogPageValue(value string, fallback, minimum, maximum int, name string) (int, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < minimum || parsed > maximum {
		return 0, echo.NewHTTPError(http.StatusBadRequest, name+" is outside the allowed range")
	}
	return parsed, nil
}
