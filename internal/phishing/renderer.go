// Package phishing provides phishing kit functionality for the WUZENGO C2 server.
package phishing

import (
	"bytes"
)

// PhishData holds the data passed to phishing templates.
type PhishData struct {
	Target        string
	BrandName     string
	BrandLogo     string
	ExfilEndpoint string
}

// RenderPhishPage renders a phishing page for the given target with the provided data.
func RenderPhishPage(target string, data PhishData) (string, error) {
	tmpl, err := GetTemplate(target)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderPhishPageMap renders a phishing page using a map for data (for backwards compatibility).
func RenderPhishPageMap(target string, data map[string]any) (string, error) {
	tmpl, err := GetTemplate(target)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
