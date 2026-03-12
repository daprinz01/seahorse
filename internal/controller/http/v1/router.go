// Package v1 implements routing paths. Each services in own file.
package v1

import (
	"net/http"
	"os"

	echoPrometheus "github.com/globocom/echo-prometheus"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	// Swagger docs.
	echoSwagger "github.com/swaggo/echo-swagger"
	_ "persianblack.com/seahorse/docs"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gopkg.in/natefinch/lumberjack.v2"

	customeMiddleware "persianblack.com/seahorse/internal/middleware"
	"persianblack.com/seahorse/internal/usecase"
)

// NewRouter -.
// Swagger spec:
// @title       Persian Black Seahorse Service
// @description A minimalistic pubsub server
// @version     1.0
// @host        localhost:8083
// @BasePath    /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name ClientId
func EchoNewRouter(handler *echo.Echo, usecase usecase.Seahorse, customMiddleware customeMiddleware.MiddlewareHandler) {
	logFileLocation := os.Getenv("LOG_FILE_LOCATION")
	handler.Pre(middleware.RemoveTrailingSlash())
	handler.IPExtractor = echo.ExtractIPFromXFFHeader()
	handler.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Output: &lumberjack.Logger{
			Filename:   logFileLocation,
			MaxSize:    50, // megabytes
			MaxBackups: 3,
			MaxAge:     28,   //days
			Compress:   true, // disabled by default
		},
		Format: "{\"@timestamp\":\"${time_rfc3339}\", \"uri\":\"${uri}\", \"remote_ip\":\"${remote_ip}\", \"host\":\"${host}\", \"id\":\"${id}\", \"method\":\"${method}\",  \"status\":\"${status}\", \"error\":\"${error}\", \"latency\":\"${latency}\", \"latency_human\":\"${latency_human}\", \"bytes_in\":\"${bytes_in}\", \"bytes_out\":\"${bytes_out}\", \"message\":\"Echo http request logger\", \"microservice\": \"swiftbon.account.service\", \"level\":\"info\", \"user_agent\":\"${user_agent}\"}",
	}))
	handler.Use(middleware.Recover())
	handler.Use(customMiddleware.TrackResponseTime)
	// e.Use(middleware.CSRF())

	// Enable metrics middleware
	handler.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		ExposeHeaders: []string{"*"},
		AllowOrigins:  []string{"*"},
		AllowHeaders:  []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, "Role", echo.HeaderAuthorization, "Refresh-Token", echo.HeaderXRealIP},
	}))
	handler.Use(echoPrometheus.MetricsMiddleware())
	handler.GET("/swagger/*", echoSwagger.WrapHandler)
	handler.GET("/metrics", echo.WrapHandler(promhttp.Handler()))
	handler.GET("/healthz", HealthCheck)

	api := handler.Group("/v1")
	{
		newCommunicationRoutes(api, usecase, customMiddleware)
	}

}

// HealthCheck godoc
// @Summary Show the status of server.
// @Description get the status of server.
// @Tags healthz
// @Accept */*
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /healthz [get]
func HealthCheck(c echo.Context) error {
	c.JSON(http.StatusOK, map[string]interface{}{
		"data": "Seahorse server is up and running",
	})
	return nil
}
