package mailgun

import (
	"context"
	"errors"
	"fmt"
	netmail "net/mail"
	"rfx/notification/email"
	"strings"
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
	return mg.sendTemplateEmail(
		"Welcome to Respected FX",
		"welcometemplate",
		rEmail,
		map[string]interface{}{"name": rName},
	)
}

func (mg *Mailgun) SendResetPinEmail(email, pin string) (int, error) {
	return mg.sendTemplateEmail(
		"Reset Your PIN",
		"passwordresettemplate",
		email,
		map[string]interface{}{"email": email, "pin": pin},
	)
}

func (mg *Mailgun) SendVerificationPinEmail(email, pin string) (int, error) {
	return mg.sendTemplateEmail(
		"Verify Your Email",
		"emailverificationtemplate",
		email,
		map[string]interface{}{"email": email, "pin": pin},
	)
}

func (mg *Mailgun) SendReferralRequestVerificationPinEmail(email, pin string) (int, error) {
	return mg.sendTemplateEmail(
		"Referral Request Verification",
		"referralTemplate",
		email,
		map[string]interface{}{"email": email, "pin": pin},
	)
}

func (mg *Mailgun) sendTemplateEmail(subject, template, recipient string, variables map[string]interface{}) (int, error) {
	normalizedRecipient, err := normalizeRecipientAddress(recipient)
	if err != nil {
		return 0, err
	}

	message := mailgun.NewMessage(mg.domain, mg.senderEmail, subject, "", normalizedRecipient)
	message.SetTemplate(template)

	for key, value := range variables {
		message.AddTemplateVariable(key, value)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = mg.client.Send(ctx, message)
	if err != nil {
		var responseErr *mailgun.UnexpectedResponseError
		if errors.As(err, &responseErr) {
			return responseErr.Actual, fmt.Errorf("mailgun send failed for %q: %w", normalizedRecipient, err)
		}

		return 0, fmt.Errorf("mailgun send failed for %q: %w", normalizedRecipient, err)
	}

	return 202, nil
}

func normalizeRecipientAddress(recipient string) (string, error) {
	recipient = strings.TrimSpace(recipient)
	if recipient == "" {
		return "", fmt.Errorf("recipient email is required")
	}

	parsedAddress, err := netmail.ParseAddress(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient email %q: %w", recipient, err)
	}

	return parsedAddress.Address, nil
}

// bulk email
//Rate
