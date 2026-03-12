package models

//BaseResponse is used to send success/error messages
type BaseResponse struct {
	ResponseCode        string      `json:"responseCode,omitempty"`
	ResponseDescription string      `json:"responseDescription,omitempty"`
	ResponseMessage     interface{} `json:"responseDetails,omitempty"`
}
