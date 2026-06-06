package resend

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
	"time"
)

type templateData struct {
	Title       string
	Preheader   string
	Intro       string
	Name        string
	Code        string
	Highlight   string
	FooterNote  string
	SecurityTag string
	Year        int
}

type pinEmailData struct {
	Title       string
	Preheader   string
	Intro       string
	Code        string
	Highlight   string
	FooterNote  string
	SecurityTag string
}

var rfxEmailTemplate = template.Must(template.New("rfx-email").Parse(`
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}}</title>
</head>
<body style="margin:0;padding:0;background:#f6f7f9;color:#171717;font-family:Arial,'Helvetica Neue',Helvetica,sans-serif;">
  <div style="display:none;max-height:0;overflow:hidden;color:#f6f7f9;line-height:1px;opacity:0;">
    {{.Preheader}}
  </div>
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="border-collapse:collapse;background:#f6f7f9;margin:0;padding:0;">
    <tr>
      <td align="center" style="padding:32px 16px;">
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="border-collapse:collapse;max-width:600px;background:#ffffff;border:1px solid #e5e7eb;border-radius:8px;overflow:hidden;">
          <tr>
            <td style="background:#111111;padding:26px 32px;border-bottom:4px solid #f5c542;">
              <div style="font-size:13px;line-height:18px;color:#f5c542;font-weight:700;text-transform:uppercase;letter-spacing:1.2px;">Respected FX</div>
              <div style="font-size:20px;line-height:28px;color:#ffffff;font-weight:700;margin-top:4px;">RFX</div>
            </td>
          </tr>
          <tr>
            <td style="padding:34px 32px 12px 32px;">
              <div style="display:inline-block;background:#fff7d6;color:#5f4600;border:1px solid #f2d575;border-radius:999px;padding:6px 12px;font-size:12px;line-height:16px;font-weight:700;text-transform:uppercase;letter-spacing:.6px;">{{.SecurityTag}}</div>
              <h1 style="margin:18px 0 12px 0;color:#111111;font-size:26px;line-height:34px;font-weight:700;letter-spacing:0;">{{.Title}}</h1>
              {{if .Name}}
              <p style="margin:0 0 16px 0;color:#363636;font-size:16px;line-height:25px;">Hello {{.Name}},</p>
              {{end}}
              <p style="margin:0 0 20px 0;color:#363636;font-size:16px;line-height:25px;">{{.Intro}}</p>
              {{if .Code}}
              <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="border-collapse:collapse;margin:28px 0;background:#111111;border-radius:8px;">
                <tr>
                  <td align="center" style="padding:24px 16px;">
                    <div style="color:#f5c542;font-size:12px;line-height:16px;font-weight:700;text-transform:uppercase;letter-spacing:1px;margin-bottom:10px;">{{.Highlight}}</div>
                    <div style="color:#ffffff;font-size:34px;line-height:42px;font-weight:700;letter-spacing:7px;font-family:Consolas,Monaco,'Courier New',monospace;">{{.Code}}</div>
                  </td>
                </tr>
              </table>
              {{end}}
              {{if .FooterNote}}
              <p style="margin:0 0 18px 0;color:#555555;font-size:14px;line-height:22px;">{{.FooterNote}}</p>
              {{end}}
            </td>
          </tr>
          <tr>
            <td style="padding:0 32px 32px 32px;">
              <div style="height:1px;background:#ececec;margin:8px 0 20px 0;"></div>
              <p style="margin:0;color:#6b7280;font-size:13px;line-height:20px;">Need help? Contact Respected FX support using the official support channel in the app.</p>
            </td>
          </tr>
        </table>
        <p style="margin:18px 0 0 0;color:#8a8f98;font-size:12px;line-height:18px;">&copy; {{.Year}} Respected FX. All rights reserved.</p>
      </td>
    </tr>
  </table>
</body>
</html>
`))

func renderWelcomeEmail(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "there"
	}

	return renderEmail(templateData{
		Title:       "Welcome to Respected FX",
		Preheader:   "Your Respected FX account has been created successfully.",
		Name:        name,
		Intro:       "Your account has been created successfully. You can now continue your onboarding and manage your FX transactions securely from the app.",
		SecurityTag: "Welcome",
	})
}

func renderPinEmail(data pinEmailData) (string, error) {
	data.Code = strings.TrimSpace(data.Code)
	if data.Code == "" {
		return "", fmt.Errorf("pin code is required")
	}

	return renderEmail(templateData{
		Title:       data.Title,
		Preheader:   data.Preheader,
		Intro:       data.Intro,
		Code:        data.Code,
		Highlight:   data.Highlight,
		FooterNote:  data.FooterNote,
		SecurityTag: data.SecurityTag,
	})
}

func renderEmail(data templateData) (string, error) {
	data.Year = time.Now().Year()

	var buf bytes.Buffer
	if err := rfxEmailTemplate.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
