package httpapi

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"schemeapp/backend/internal/security"
)

// ErrorLoggingMiddleware logs every request and records returned handler errors
// before Echo converts them to HTTP responses. It deliberately omits query
// strings, request bodies, credentials, and other sensitive headers.
func ErrorLoggingMiddleware(logger *slog.Logger, environment string) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		HandleError:  true,
		LogLatency:   true,
		LogMethod:    true,
		LogURIPath:   true,
		LogRoutePath: true,
		LogRequestID: true,
		LogStatus:    true,
		LogValuesFunc: func(c *echo.Context, values middleware.RequestLoggerValues) error {
			requestID := values.RequestID
			if requestID == "" {
				requestID, _ = c.Get("requestID").(string)
			}
			path := values.URIPath
			if path == "" {
				path = c.Request().URL.Path
			}
			route := values.RoutePath
			if route == "" {
				route = path
			}
			attributes := []any{
				"service", "bfsm-api",
				"environment", environment,
				"request_id", requestID,
				"method", values.Method,
				"route", route,
				"path", path,
				"status", values.Status,
				"latency_ms", float64(values.Latency) / float64(time.Millisecond),
			}
			if claims, ok := c.Get("claims").(*security.AccessClaims); ok && claims != nil {
				attributes = append(attributes, "actor_user_id", claims.Subject, "account_type", claims.Type())
			}
			if values.Error != nil {
				attributes = append(attributes, "error_type", errorType(values.Error), "error", values.Error.Error())
			} else if values.Status >= http.StatusInternalServerError {
				attributes = append(attributes, "error", "handler returned a server-error status without an error")
			} else if values.Status >= http.StatusBadRequest {
				attributes = append(attributes, "error", "handler returned an error status without an error")
			}

			ctx := c.Request().Context()
			switch {
			case values.Error != nil && (values.Status >= http.StatusInternalServerError || (values.Status < http.StatusBadRequest && !isClientError(values.Error))):
				logger.Log(ctx, slog.LevelError, "http request failed", attributes...)
			case values.Error != nil || values.Status >= http.StatusBadRequest:
				logger.Log(ctx, slog.LevelWarn, "http request rejected", attributes...)
			default:
				logger.Log(ctx, slog.LevelInfo, "http request completed", attributes...)
			}
			return nil
		},
	})
}

func isClientError(err error) bool {
	var statusCoder echo.HTTPStatusCoder
	if errors.As(err, &statusCoder) {
		return statusCoder.StatusCode() >= http.StatusBadRequest && statusCoder.StatusCode() < http.StatusInternalServerError
	}
	return false
}

func errorType(err error) string {
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		if cause := errors.Unwrap(httpErr); cause != nil {
			return fmt.Sprintf("%T", cause)
		}
		return "http_error"
	}
	return fmt.Sprintf("%T", err)
}

func httpErrorHandler(logger *slog.Logger) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		if response, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil && response.Committed {
			return
		}

		status := http.StatusInternalServerError
		message := "internal server error"
		var statusCoder echo.HTTPStatusCoder
		if errors.As(err, &statusCoder) {
			if code := statusCoder.StatusCode(); code >= 400 && code <= 599 {
				status = code
			}
		}
		if status < http.StatusInternalServerError {
			message = http.StatusText(status)
			var httpErr *echo.HTTPError
			if errors.As(err, &httpErr) && httpErr.Message != "" {
				message = httpErr.Message
			}
		}

		requestID, _ := c.Get("requestID").(string)
		if requestID != "" {
			c.Response().Header().Set(echo.HeaderXRequestID, requestID)
		}
		var writeErr error
		if c.Request().Method == http.MethodHead {
			writeErr = c.NoContent(status)
		} else {
			writeErr = c.JSON(status, map[string]string{"message": message, "requestId": requestID})
		}
		if writeErr != nil {
			logger.Error("could not write http error response", "request_id", requestID, "path", c.Request().URL.Path, "error", writeErr)
		}
	}
}
