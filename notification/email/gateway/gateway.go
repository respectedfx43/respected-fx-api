package gateway

import (
	"rfx/notification/email"
	"rfx/notification/email/mailgun"
	"rfx/notification/email/sendgrid"
)

type ETYPE string

const (
	SENDGRID ETYPE = "sendgrid"
	MAILGUN  ETYPE = "mailgun"
)

func EConnect(options ETYPE, Config map[string]string) email.Interface {
	switch options {
	case SENDGRID:
		return sendgrid.InitSendGridDBInstance(Config)
	case MAILGUN:
		return mailgun.InitMailgunInstance(Config)
	}
	return nil
}
