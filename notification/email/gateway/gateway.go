package gateway

import (
	"rfx/notification/email"
	"rfx/notification/email/resend"
	"rfx/notification/email/sendgrid"
)

type ETYPE string

const (
	SENDGRID ETYPE = "sendgrid"
	RESEND   ETYPE = "resend"
)

func EConnect(options ETYPE, Config map[string]string) email.Interface {
	switch options {
	case SENDGRID:
		return sendgrid.InitSendGridDBInstance(Config)
	case RESEND:
		return resend.InitResendInstance(Config)
	}
	return nil
}
