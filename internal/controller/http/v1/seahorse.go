package v1

import (
	"github.com/labstack/echo/v4"
	"persianblack.com/seahorse/internal/middleware"
	"persianblack.com/seahorse/internal/usecase"
)

type seahorseRoutes struct {
	usecase usecase.Seahorse
}

func newCommunicationRoutes(handler *echo.Group, t usecase.Seahorse, customMiddleware middleware.MiddlewareHandler) {
	// routes := &seahorseRoutes{t}

	auth := handler.Group("/api")
	{

		auth.Use(customMiddleware.Authorize)
		// auth.POST("/sms", routes.sendSMS)
		// auth.POST("/email", routes.sendEmail)
		// auth.GET("/sms", routes.getSMS)
		// auth.GET("/email", routes.getEmail)
	}
}

// // @Summary     Send SMS
// // @Description Send an sms message to the entered phonenumber
// // @ID          send-sms
// // @Tags  	    SMS
// // @Accept      json
// // @Produce     json
// // @Param       request body models.SendSmsRequest true "Enter the phonenumber and message"
// // @Success     200 {object} models.BaseResponse
// // @Failure     400 {object} models.BaseResponse
// // @Failure     500 {object} models.BaseResponse
// // @Router      /v1/api/sms [post]
// func (r *seahorseRoutes) sendSMS(c echo.Context) error {
// 	request := new(models.SendSmsRequest)
// 	if err := c.Bind(&request); err != nil {
// 		log.Error(err, "http - v1 - sendSMS")
// 		errorResponse(c, http.StatusBadRequest, models.MODEL_VALIDATION_ERROR_CODE, models.MODEL_VALIDATION_ERROR_MESSAGE)
// 		return err
// 	}

// 	response, err := r.usecase.SendSMS(
// 		c.Request().Context(),
// 		request,
// 	)
// 	if err != nil {
// 		log.Error(err, "http - v1 - sendSMS")
// 		errorResponse(c, http.StatusOK, response.ResponseCode, response.ResponseDescription)
// 		return err
// 	}

// 	c.JSON(http.StatusOK, response)
// 	return nil
// }

// // @Summary     Get Sent SMS
// // @Description Get all sent sms
// // @ID          get-sms
// // @Tags  	    SMS
// // @Accept      json
// // @Produce     json
// // @Success     200 {object} models.BaseResponse
// // @Failure     400 {object} models.BaseResponse
// // @Failure     500 {object} models.BaseResponse
// // @Router      /v1/api/sms [get]
// func (r *seahorseRoutes) getSMS(c echo.Context) error {

// 	response, err := r.usecase.GetSentSMSMessages(
// 		c.Request().Context(),
// 	)
// 	if err != nil {
// 		log.Error(err, "http - v1 - getSMS")
// 		errorResponse(c, http.StatusOK, response.ResponseCode, response.ResponseDescription)
// 		return err
// 	}

// 	c.JSON(http.StatusOK, response)
// 	return nil
// }

// // @Summary     Send Email
// // @Description Send an email message to maximum of 10 receipients at once
// // @ID          send-email
// // @Tags  	    Email
// // @Accept      json
// // @Produce     json
// // @Param       request body models.SendEmailRequest true "Enter the email message, sender and recipients"
// // @Success     200 {object} models.BaseResponse
// // @Failure     400 {object} models.BaseResponse
// // @Failure     500 {object} models.BaseResponse
// // @Router      /v1/api/email [post]
// func (r *seahorseRoutes) sendEmail(c echo.Context) error {
// 	request := new(models.SendEmailRequest)
// 	if err := c.Bind(&request); err != nil {
// 		log.Error(err, "http - v1 - sendEmail")
// 		errorResponse(c, http.StatusBadRequest, models.MODEL_VALIDATION_ERROR_CODE, models.MODEL_VALIDATION_ERROR_MESSAGE)
// 		return err
// 	}

// 	response, err := r.usecase.SendEmail(
// 		c.Request().Context(),
// 		request,
// 	)
// 	if err != nil {
// 		log.Error(err, "http - v1 - sendEmail")
// 		errorResponse(c, http.StatusOK, response.ResponseCode, response.ResponseDescription)

// 		return err
// 	}

// 	c.JSON(http.StatusOK, response)
// 	return nil
// }

// // @Summary     Get Sent Emails
// // @Description Get all sent emails
// // @ID          get-email
// // @Tags  	    Email
// // @Accept      json
// // @Produce     json
// // @Success     200 {object} models.BaseResponse
// // @Failure     400 {object} models.BaseResponse
// // @Failure     500 {object} models.BaseResponse
// // @Router      /v1/api/email [get]
// func (r *seahorseRoutes) getEmail(c echo.Context) error {

// 	response, err := r.usecase.GetSentEmails(
// 		c.Request().Context(),
// 	)
// 	if err != nil {
// 		log.Error(err, "http - v1 - getEmail")
// 		errorResponse(c, http.StatusOK, response.ResponseCode, response.ResponseDescription)
// 		return err
// 	}

// 	c.JSON(http.StatusOK, response)
// 	return nil
// }
