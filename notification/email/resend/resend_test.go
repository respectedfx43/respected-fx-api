package resend

import (
	"context"
	"errors"
	"strings"
	"testing"

	resendgo "github.com/resend/resend-go/v2"
)

type mockEmailsSvc struct {
	requests []*resendgo.SendEmailRequest
	err      error
}

func (m *mockEmailsSvc) Send(params *resendgo.SendEmailRequest) (*resendgo.SendEmailResponse, error) {
	m.requests = append(m.requests, params)
	if m.err != nil {
		return nil, m.err
	}
	return &resendgo.SendEmailResponse{Id: "email_123"}, nil
}

func (m *mockEmailsSvc) SendWithContext(ctx context.Context, params *resendgo.SendEmailRequest) (*resendgo.SendEmailResponse, error) {
	return m.Send(params)
}

func (m *mockEmailsSvc) SendWithOptions(ctx context.Context, params *resendgo.SendEmailRequest, options *resendgo.SendEmailOptions) (*resendgo.SendEmailResponse, error) {
	return m.Send(params)
}

func (m *mockEmailsSvc) CancelWithContext(ctx context.Context, emailID string) (*resendgo.CancelScheduledEmailResponse, error) {
	return nil, nil
}

func (m *mockEmailsSvc) Cancel(emailID string) (*resendgo.CancelScheduledEmailResponse, error) {
	return nil, nil
}

func (m *mockEmailsSvc) UpdateWithContext(ctx context.Context, params *resendgo.UpdateEmailRequest) (*resendgo.UpdateEmailResponse, error) {
	return nil, nil
}

func (m *mockEmailsSvc) Update(params *resendgo.UpdateEmailRequest) (*resendgo.UpdateEmailResponse, error) {
	return nil, nil
}

func (m *mockEmailsSvc) GetWithContext(ctx context.Context, emailID string) (*resendgo.Email, error) {
	return nil, nil
}

func (m *mockEmailsSvc) Get(emailID string) (*resendgo.Email, error) {
	return nil, nil
}

func (m *mockEmailsSvc) ListWithOptions(ctx context.Context, options *resendgo.ListOptions) (resendgo.ListEmailsResponse, error) {
	return resendgo.ListEmailsResponse{}, nil
}

func (m *mockEmailsSvc) ListWithContext(ctx context.Context) (resendgo.ListEmailsResponse, error) {
	return resendgo.ListEmailsResponse{}, nil
}

func (m *mockEmailsSvc) List() (resendgo.ListEmailsResponse, error) {
	return resendgo.ListEmailsResponse{}, nil
}

func TestRenderWelcomeEmailEscapesDynamicValues(t *testing.T) {
	html, err := renderWelcomeEmail(`<script>alert("x")</script>`)
	if err != nil {
		t.Fatalf("RenderWelcomeEmail returned error: %v", err)
	}

	if strings.Contains(html, `<script>`) {
		t.Fatalf("expected dynamic name to be escaped, got %s", html)
	}

	if !strings.Contains(html, "Welcome to Respected FX") {
		t.Fatalf("expected welcome title in html")
	}

	if !strings.Contains(html, "Respected FX") || !strings.Contains(html, "#f5c542") {
		t.Fatalf("expected RFX brand and yellow accent in html")
	}
}

func TestRenderPinEmailRequiresCodeAndEscapesCode(t *testing.T) {
	_, err := renderPinEmail(pinEmailData{
		Title: "Verify Your Email",
	})
	if err == nil {
		t.Fatalf("expected missing code to return an error")
	}

	html, err := renderPinEmail(pinEmailData{
		Title:       "Verify Your Email",
		Preheader:   "Use this code to verify your email.",
		Intro:       "Enter this code.",
		Code:        `<1234>`,
		Highlight:   "Email verification code",
		FooterNote:  "This code expires in 10 minutes.",
		SecurityTag: "Account verification",
	})
	if err != nil {
		t.Fatalf("RenderPinEmail returned error: %v", err)
	}

	if strings.Contains(html, `<1234>`) {
		t.Fatalf("expected code to be escaped, got %s", html)
	}

	if !strings.Contains(html, "&lt;1234&gt;") {
		t.Fatalf("expected escaped code in html")
	}
}

func TestSendWelcomeEmailSendsViaResend(t *testing.T) {
	mock := &mockEmailsSvc{}
	rs := newResendInstance(mock, "test-key", "Respected FX <no-reply@example.com>")

	status, err := rs.SendWelcomeEmail("Ada", " Ada <ada@example.com> ")
	if err != nil {
		t.Fatalf("SendWelcomeEmail returned error: %v", err)
	}

	if status != acceptedStatusCode {
		t.Fatalf("expected status %d, got %d", acceptedStatusCode, status)
	}

	if len(mock.requests) != 1 {
		t.Fatalf("expected one request, got %d", len(mock.requests))
	}

	req := mock.requests[0]
	if req.From != "Respected FX <no-reply@example.com>" {
		t.Fatalf("unexpected from address: %q", req.From)
	}
	if len(req.To) != 1 || req.To[0] != "ada@example.com" {
		t.Fatalf("unexpected recipients: %#v", req.To)
	}
	if req.Subject != "Welcome to Respected FX" {
		t.Fatalf("unexpected subject: %q", req.Subject)
	}
	if !strings.Contains(req.Html, "Hello Ada") {
		t.Fatalf("expected rendered name in html")
	}
}

func TestSendPinMethodsRenderExpectedSubjects(t *testing.T) {
	tests := []struct {
		name    string
		send    func(*Resend) (int, error)
		subject string
		body    string
	}{
		{
			name:    "reset",
			send:    func(rs *Resend) (int, error) { return rs.SendResetPinEmail("user@example.com", "1234") },
			subject: "Reset Your PIN",
			body:    "Password reset code",
		},
		{
			name:    "verification",
			send:    func(rs *Resend) (int, error) { return rs.SendVerificationPinEmail("user@example.com", "5678") },
			subject: "Verify Your Email",
			body:    "Email verification code",
		},
		{
			name: "referral",
			send: func(rs *Resend) (int, error) {
				return rs.SendReferralRequestVerificationPinEmail("user@example.com", "9012")
			},
			subject: "Referral Request Verification",
			body:    "Referral verification code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockEmailsSvc{}
			rs := newResendInstance(mock, "test-key", "Respected FX <no-reply@example.com>")

			status, err := tt.send(rs)
			if err != nil {
				t.Fatalf("send returned error: %v", err)
			}
			if status != acceptedStatusCode {
				t.Fatalf("expected status %d, got %d", acceptedStatusCode, status)
			}
			if len(mock.requests) != 1 {
				t.Fatalf("expected one request, got %d", len(mock.requests))
			}
			if mock.requests[0].Subject != tt.subject {
				t.Fatalf("expected subject %q, got %q", tt.subject, mock.requests[0].Subject)
			}
			if !strings.Contains(mock.requests[0].Html, tt.body) {
				t.Fatalf("expected html to contain %q", tt.body)
			}
		})
	}
}

func TestInvalidRecipientDoesNotCallResend(t *testing.T) {
	mock := &mockEmailsSvc{}
	rs := newResendInstance(mock, "test-key", "Respected FX <no-reply@example.com>")

	status, err := rs.SendResetPinEmail("not an email", "1234")
	if err == nil {
		t.Fatalf("expected invalid recipient error")
	}

	if status != 0 {
		t.Fatalf("expected zero status for invalid recipient, got %d", status)
	}

	if len(mock.requests) != 0 {
		t.Fatalf("expected no resend calls, got %d", len(mock.requests))
	}
}

func TestMissingFromDoesNotCallResend(t *testing.T) {
	mock := &mockEmailsSvc{}
	rs := newResendInstance(mock, "test-key", "")

	status, err := rs.SendResetPinEmail("user@example.com", "1234")
	if err == nil {
		t.Fatalf("expected missing from error")
	}

	if status != 0 {
		t.Fatalf("expected zero status for missing from, got %d", status)
	}

	if len(mock.requests) != 0 {
		t.Fatalf("expected no resend calls, got %d", len(mock.requests))
	}
}

func TestMissingAPIKeyDoesNotCallResend(t *testing.T) {
	mock := &mockEmailsSvc{}
	rs := newResendInstance(mock, "", "Respected FX <no-reply@example.com>")

	status, err := rs.SendResetPinEmail("user@example.com", "1234")
	if err == nil {
		t.Fatalf("expected missing API key error")
	}

	if status != 0 {
		t.Fatalf("expected zero status for missing API key, got %d", status)
	}

	if len(mock.requests) != 0 {
		t.Fatalf("expected no resend calls, got %d", len(mock.requests))
	}
}

func TestResendErrorsAreWrapped(t *testing.T) {
	mock := &mockEmailsSvc{err: errors.New("api failed")}
	rs := newResendInstance(mock, "test-key", "Respected FX <no-reply@example.com>")

	_, err := rs.SendResetPinEmail("user@example.com", "1234")
	if err == nil {
		t.Fatalf("expected resend error")
	}

	if !strings.Contains(err.Error(), "resend send failed") {
		t.Fatalf("expected wrapped resend error, got %v", err)
	}
}
