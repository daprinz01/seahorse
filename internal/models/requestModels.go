package models

import (
	"github.com/google/uuid"
)

type RegisterConsumerRequest struct {
	ConsumerGroup string          `json:"consumer_group"`
	Server        string          `json:"server"`
	Topics        []ConsumerTopic `json:"topics"`
}
type ConsumerTopic struct {
	Name string `json:"name"`
	TTL  int32  `json:"ttl"`
}
type PublishRequest struct {
	Topic   string `json:"topic"`
	Message string `json:"message"`
}

type ConsumerEvents struct {
	ID        uuid.UUID `json:"id"`
	TopicName string    `json:"topic_name"`
	Message   string    `json:"message"`
	Server    string    `json:"server"`
}

// SendSmsRequest is used to receive sms request
type SendSmsRequest struct {
	Phone   string `json:"phonenumber"`
	Message string `json:"message"`
}

// SendEmailRequest is used to get email request
type SendEmailRequest struct {
	From           EmailAddress      `json:"from"`
	To             []EmailAddress    `json:"to"`
	CC             []EmailAddress    `json:"cc"`
	BCC            []EmailAddress    `json:"bcc"`
	Subject        string            `json:"subject"`
	Message        string            `json:"message"`
	AttachmentName []EmailAttachment `json:"attachments"`
}

// NewsLetterList is used to send newsletter to multiple recipients
type NewsLetterList []struct {
	Name    string
	Address string
}

// EmailAddress is used to collect name and email of recipients
type EmailAddress struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// EmailAttachment is used to send attachments
type EmailAttachment struct {
	FileName string `json:"fileName"`
	Base64   string `json:"base64"`
}

// OtpRequest is used to collect name and email of recipients
type OtpRequest struct {
	Email       string `json:"email"`
	Purpose     string `json:"purpose"`
	Application string `json:"application"`
}
