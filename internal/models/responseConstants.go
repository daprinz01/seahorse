package models

const SUCCESS_RESPONSE_CODE = "00"
const SUCCESS_RESPONSE_MESSAGE = "Success"
const EMAIL_RECEIVED_FOR_SENDING = "Email received for sending..."
const SMS_RECEIVED_FOR_SENDING = "SMS received for sending..."

const MODEL_VALIDATION_ERROR_CODE = "02"
const MODEL_VALIDATION_ERROR_MESSAGE = "Request is in an incorrect manner. Kindly check your request and try again."
const MISSING_RECIPIENT_OR_SENDER = "invalid request, from and to must have a value"
const PHONENUMBER_CANNOT_BE_NIL = "phone number is required"

const NO_RECORD_FOUND_ERROR_CODE = "06"
const NO_RECORD_FOUND_ERROR_MESSAGE = "No record found"

const INVALID_AUTHENTICATION_SCHEME_ERROR_CODE = "10"
const INVALID_AUTHENTICATION_SCHEME_ERROR_MESSAGE = "Unsupported authentication scheme type"

const UNAUTHORIZED_ERROR_CODE = "11"
const UNAUTHORIZED_ERROR_MESSAGE = "Sorry, you are not authorized to carry out this operation."

const ACCOUNT_LOCKOUT_ERROR_CODE = "12"
const ACCOUNT_LOCKOUT_ERROR_MESSAGE = "Sorry you exceeded the maximum login attempts... Kindly reset your password to continue..."

const SQL_ERROR_CODE = "98"
const SQL_ERROR_MESSAGE = "Error occurred while running an operation. Please contact our support if error persists after 3 trials."

const GENERAL_ERROR_CODE = "99"
const GENERAL_ERROR_MESSAGE = "Unexpected error occurred. Please contact our support if error persists after 3 trials."
