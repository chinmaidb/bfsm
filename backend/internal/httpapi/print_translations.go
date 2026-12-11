package httpapi

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"schemeapp/backend/internal/application"
)

func (a *API) listPrintTranslations(c *echo.Context) error {
	items, err := a.service.ListPrintTranslations(c.Request().Context())
	if err != nil {
		return serviceError(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (a *API) updatePrintTranslations(c *echo.Context) error {
	var inputs []application.PrintTranslationInput
	if err := c.Bind(&inputs); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid print translations")
	}
	items, err := a.service.SavePrintTranslations(c.Request().Context(), a.actor(c), inputs)
	if err != nil {
		return serviceError(err)
	}
	return c.JSON(http.StatusOK, items)
}
