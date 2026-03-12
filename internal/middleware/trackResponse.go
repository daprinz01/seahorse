package middleware

import (
	"fmt"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/labstack/echo/v4"
)

// TrackResponseTime is used to track the response time of api calls
func (mh *MiddlewareHandler) TrackResponseTime(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		fields := log.Fields{"microservice": "persian.black.devtroy.auth.service", "function": "TrackResponseTime", "application": "auth"}
		// Measure response time
		start := time.Now()
		if err := next(c); err != nil {
			c.Error(err)
		}
		responseTime := time.Since(start)

		// Write it to the log
		log.WithFields(fields).Info(fmt.Sprintf("Http request executed in %v", responseTime))
		return nil
	}

}
