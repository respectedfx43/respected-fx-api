package sendgrid

import (
	"rfx/notification/email"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type SendGrid struct {
	client      *sendgrid.Client
	senderName  string
	senderEmail string
}

// InitSendGridInstance is a constructor function for initializing an instance of SendGrid
func InitSendGridDBInstance(Config map[string]string) email.Interface {
	return &SendGrid{
		client:      sendgrid.NewSendClient(Config["API_KEY"]),
		senderName:  Config["SENDER_NAME"],
		senderEmail: Config["SENDER_EMAIL"],
	}
}

func (sg *SendGrid) SendWelcomeEmail(rName, rEmail string) (int, error) {
	newMail := mail.NewV3Mail()
	email := mail.NewEmail(sg.senderName, sg.senderEmail)
	newMail.SetFrom(email)

	//Set email template ID
	newMail.SetTemplateID("d-51df7603a0ba4650ac04cf81d3674765")

	//Create new Personalization
	p := mail.NewPersonalization()

	tos := []*mail.Email{
		mail.NewEmail(rName, rEmail),
	}
	p.AddTos(tos...)

	//Set dynamic email template data.
	p.SetDynamicTemplateData("name", rName)

	newMail.AddPersonalizations(p)

	// check for responce status code 202
	res, err := sg.client.Send(newMail)

	return res.StatusCode, err
}

func (sg *SendGrid) SendResetPinEmail(email, pin string) (int, error) {
	newMail := mail.NewV3Mail()
	newEmail := mail.NewEmail(sg.senderName, sg.senderEmail)
	newMail.SetFrom(newEmail)

	//Set email template ID
	newMail.SetTemplateID("d-f223b4bca6ba4e5c88f6284e6d5893fc")

	//Create new Personalization
	p := mail.NewPersonalization()
	tos := []*mail.Email{
		mail.NewEmail("", email),
	}
	p.AddTos(tos...)

	//Set dynamic email template data.
	p.SetDynamicTemplateData("email", email)
	p.SetDynamicTemplateData("pin", pin)

	newMail.AddPersonalizations(p)

	// check for responce status code 202
	res, err := sg.client.Send(newMail)

	return res.StatusCode, err
}

func (sg *SendGrid) SendVerificationPinEmail(email, pin string) (int, error) {
	newMail := mail.NewV3Mail()
	newEmail := mail.NewEmail(sg.senderName, sg.senderEmail)
	newMail.SetFrom(newEmail)

	//Set email template ID
	newMail.SetTemplateID("d-78e6bcb0dd1c44aabc508230a8e19157")

	//Create new Personalization
	p := mail.NewPersonalization()
	tos := []*mail.Email{
		mail.NewEmail("", email),
	}
	p.AddTos(tos...)

	//Set dynamic email template data.
	p.SetDynamicTemplateData("email", email)
	p.SetDynamicTemplateData("pin", pin)

	newMail.AddPersonalizations(p)

	// check for responce status code 202
	res, err := sg.client.Send(newMail)

	return res.StatusCode, err
}

func (sg *SendGrid) SendReferralRequestVerificationPinEmail(email, pin string) (int, error) {
	newMail := mail.NewV3Mail()
	newEmail := mail.NewEmail(sg.senderName, sg.senderEmail)
	newMail.SetFrom(newEmail)

	//Set email template ID
	newMail.SetTemplateID("d-79407e8095c041f3a8e2c0649f7fc2c3")

	//Create new Personalization
	p := mail.NewPersonalization()
	tos := []*mail.Email{
		mail.NewEmail("", email),
	}
	p.AddTos(tos...)

	//Set dynamic email template data.
	p.SetDynamicTemplateData("email", email)
	p.SetDynamicTemplateData("pin", pin)

	newMail.AddPersonalizations(p)

	// check for responce status code 202
	res, err := sg.client.Send(newMail)

	return res.StatusCode, err
}

// func (sg *SendGrid) SendMultiEmail() error {}

// bulk email
//Rate
