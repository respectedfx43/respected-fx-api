package resend

import (
	"fmt"
	netmail "net/mail"
	"rfx/notification/email"
	"strings"

	resendgo "github.com/resend/resend-go/v2"
)

const acceptedStatusCode = 202

type Resend struct {
	emails      resendgo.EmailsSvc
	apiKey      string
	fromAddress string
}

func InitResendInstance(Config map[string]string) email.Interface {
	apiKey := strings.TrimSpace(Config["API_KEY"])
	client := resendgo.NewClient(apiKey)
	return newResendInstance(client.Emails, apiKey, Config["FROM"])
}

func newResendInstance(emails resendgo.EmailsSvc, apiKey, fromAddress string) *Resend {
	return &Resend{
		emails:      emails,
		apiKey:      strings.TrimSpace(apiKey),
		fromAddress: strings.TrimSpace(fromAddress),
	}
}

func (rs *Resend) SendWelcomeEmail(rName, rEmail string) (int, error) {
	html, err := renderWelcomeEmail(rName)
	if err != nil {
		return 0, err
	}

	return rs.sendHTML("Welcome to Respected FX", rEmail, html)
}

func (rs *Resend) SendResetPinEmail(email, pin string) (int, error) {
	html, err := renderPinEmail(pinEmailData{
		Title:       "Reset Your PIN",
		Preheader:   "Use this code to reset your Respected FX PIN.",
		Intro:       "We received a request to reset your Respected FX PIN. Enter the code below to continue.",
		Code:        pin,
		Highlight:   "Password reset code",
		FooterNote:  "This code expires in 10 minutes. If you did not request a reset, you can safely ignore this email.",
		SecurityTag: "Security notice",
	})
	if err != nil {
		return 0, err
	}

	return rs.sendHTML("Reset Your PIN", email, html)
}

func (rs *Resend) SendVerificationPinEmail(email, pin string) (int, error) {
	html, err := renderPinEmail(pinEmailData{
		Title:       "Verify Your Email",
		Preheader:   "Use this code to verify your Respected FX email address.",
		Intro:       "Thanks for starting your Respected FX registration. Enter the verification code below to confirm this email address.",
		Code:        pin,
		Highlight:   "Email verification code",
		FooterNote:  "This code expires in 10 minutes. If you did not request this verification, no action is needed.",
		SecurityTag: "Account verification",
	})
	if err != nil {
		return 0, err
	}

	return rs.sendHTML("Verify Your Email", email, html)
}

func (rs *Resend) SendReferralRequestVerificationPinEmail(email, pin string) (int, error) {
	html, err := renderPinEmail(pinEmailData{
		Title:       "Referral Request Verification",
		Preheader:   "Use this code to verify your referral bonus request.",
		Intro:       "Enter the code below to verify your referral request before it is processed.",
		Code:        pin,
		Highlight:   "Referral verification code",
		FooterNote:  "This code expires in 10 minutes. If you did not make this request, please ignore this email.",
		SecurityTag: "Referral security",
	})
	if err != nil {
		return 0, err
	}

	return rs.sendHTML("Referral Request Verification", email, html)
}

func (rs *Resend) sendHTML(subject, recipient, htmlBody string) (int, error) {
	if rs.emails == nil {
		return 0, fmt.Errorf("resend email client is not configured")
	}

	if rs.apiKey == "" {
		return 0, fmt.Errorf("RESEND_API_KEY is required")
	}

	if rs.fromAddress == "" {
		return 0, fmt.Errorf("RESEND_FROM is required")
	}

	normalizedRecipient, err := normalizeRecipientAddress(recipient)
	if err != nil {
		return 0, err
	}

	_, err = rs.emails.Send(&resendgo.SendEmailRequest{
		From:    rs.fromAddress,
		To:      []string{normalizedRecipient},
		Subject: subject,
		Html:    htmlBody,
		Text:    fallbackText(subject),
	})
	if err != nil {
		return 0, fmt.Errorf("resend send failed for %q: %w", normalizedRecipient, err)
	}

	return acceptedStatusCode, nil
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

func fallbackText(subject string) string {
	return subject + " from Respected FX. Please open this email in an HTML-capable email client for the full message."
}
