package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/internal/models"
)

// Authorize is used to track the response time of api calls
func (mh *MiddlewareHandler) Authorize(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		fields := log.Fields{"microservice": "persian.black.communication.service", "function": "Authorize", "application": "communication"}
		approvedClientID := mh.config.ClientId
		clientId := c.Request().Header.Get("Client_Id")
		errorResponse := new(models.BaseResponse)

		if !strings.EqualFold(approvedClientID, clientId) {
			errorResponse.ResponseCode = "99"
			errorResponse.ResponseDescription = "Unauthorized"
			log.WithFields(fields).WithFields(log.Fields{"responseCode": errorResponse.ResponseCode, "responseDescription": errorResponse.ResponseDescription}).Error("Unauthorized client trying to access resource")
			c.JSON(http.StatusUnauthorized, errorResponse)
			return fmt.Errorf("UNAUTHORIZED CLIENT")
		}
		// Write it to the log
		log.WithFields(fields).Info("Client is authorized")
		if err := next(c); err != nil {
			c.Error(err)
		}
		return nil
	}

}
