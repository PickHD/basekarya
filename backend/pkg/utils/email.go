package utils

import (
	"html/template"
	"strings"
)

// RenderEmail fills in an email template and escapes the values for HTML.
func RenderEmail(text string, data any) (string, error) {
	tmpl, err := template.New("email").Parse(text)
	if err != nil {
		return "", err
	}
	var body strings.Builder
	if err := tmpl.Execute(&body, data); err != nil {
		return "", err
	}
	return body.String(), nil
}
