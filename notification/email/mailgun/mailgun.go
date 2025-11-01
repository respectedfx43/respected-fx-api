package mailgun

import (
	"context"
	"log"
	"rfx/notification/email"
	"time"

	"github.com/mailgun/mailgun-go/v5"
)

type Mailgun struct {
	client      *mailgun.Client
	senderName  string
	senderEmail string
	domain      string
}

// InitMailgunInstance is a constructor function for initializing an instance of Mailgun
func InitMailgunInstance(Config map[string]string) email.Interface {
	return &Mailgun{
		client:      mailgun.NewMailgun(Config["API_KEY"]),
		senderName:  Config["SENDER_NAME"],
		senderEmail: Config["SENDER_EMAIL"],
		domain:      Config["DOMAIN"],
	}
}

func (mg *Mailgun) SendWelcomeEmail(rName, rEmail string) (int, error) {
	message := mailgun.NewMessage(mg.domain, mg.senderEmail, "Welcome to Respected FX", "", rEmail)
	message.SetTemplate("welcometemplate") // Set your template name here
	message.AddTemplateVariable("name", rName)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	_, err := mg.client.Send(ctx, message)
	if err != nil {
		log.Fatal(err)
		return 0, err
	}

	return 0, nil
}

func (mg *Mailgun) SendResetPinEmail(email, pin string) (int, error) {
	message := mailgun.NewMessage(mg.domain, mg.senderEmail, "Reset Your PIN", "", email)
	message.SetTemplate("passwordresettemplate")
	message.AddTemplateVariable("email", email)
	message.AddTemplateVariable("pin", pin)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	_, err := mg.client.Send(ctx, message)
	if err != nil {
		log.Fatal(err)
		return 0, err
	}

	return 0, nil
}

func (mg *Mailgun) SendVerificationPinEmail(email, pin string) (int, error) {
	message := mailgun.NewMessage(mg.domain, mg.senderEmail, "Verify Your Email", "", email)
	message.SetTemplate("emailverificationtemplate")
	message.AddTemplateVariable("email", email)
	message.AddTemplateVariable("pin", pin)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	_, err := mg.client.Send(ctx, message)
	if err != nil {
		log.Fatal(err)
		return 0, err
	}

	return 0, nil
}

func (mg *Mailgun) SendReferralRequestVerificationPinEmail(email, pin string) (int, error) {
	message := mailgun.NewMessage(mg.domain, mg.senderEmail, "Referral Request Verification", "", email)
	message.SetTemplate("referralTemplate")
	message.AddTemplateVariable("email", email)
	message.AddTemplateVariable("pin", pin)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	_, err := mg.client.Send(ctx, message)
	if err != nil {
		log.Fatal(err)
		return 0, err
	}

	return 0, nil
}

// func (mg *Mailgun) SendMultiEmail() error {}

// bulk email
//Rate
