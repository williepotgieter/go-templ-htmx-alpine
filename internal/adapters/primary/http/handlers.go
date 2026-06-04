package httpadapter

import (
	"bytes"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/williepotgieter/go-templ-htmx-alpine/internal/adapters/primary/http/views/components"
)

func HelloHandler(c *echo.Context) error {

	name := c.Param("name")
	if len(name) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "missing name param")
	}

	component := components.Hello(name)

	buf := bytes.NewBuffer([]byte{})

	if err := component.Render(c.Request().Context(), buf); err != nil {
		message := "unable to render component"
		c.Logger().ErrorContext(c.Request().Context(), message, "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, message)
	}

	return c.HTML(http.StatusOK, buf.String())
}
