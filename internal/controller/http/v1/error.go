package v1

import (
	"github.com/labstack/echo/v4"
	"persianblack.com/seahorse/internal/models"
)

func errorResponse(c echo.Context, httpResponseCode int, responseCode, responseMessage string) {
	c.JSON(httpResponseCode, models.BaseResponse{
		ResponseCode:        responseCode,
		ResponseDescription: responseMessage,
	})
}
