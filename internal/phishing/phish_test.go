// Package phishing provides phishing kit functionality for the WUZENGO C2 server.
package phishing

import (
	"testing"
)

func TestTemplateNames(t *testing.T) {
	names, err := TemplateNames()
	if err != nil {
		t.Fatalf("TemplateNames() error: %v", err)
	}

	expected := []string{"binance", "coinbase", "metamask", "trustwallet", "exodus"}
	for _, exp := range expected {
		found := false
		for _, name := range names {
			if name == exp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected template %q not found in %v", exp, names)
		}
	}
}

func TestGetTemplate(t *testing.T) {
	for _, name := range []string{"binance", "coinbase", "metamask", "trustwallet", "exodus"} {
		tmpl, err := GetTemplate(name)
		if err != nil {
			t.Errorf("GetTemplate(%q) error: %v", name, err)
			continue
		}
		if tmpl == nil {
			t.Errorf("GetTemplate(%q) returned nil", name)
		}
	}

	// Test non-existent template
	_, err := GetTemplate("nonexistent")
	if err == nil {
		t.Error("GetTemplate(nonexistent) should return error")
	}
}

func TestRenderPhishPage(t *testing.T) {
	data := PhishData{
		Target:        "binance",
		BrandName:     "Binance",
		BrandLogo:     "https://example.com/logo.png",
		ExfilEndpoint: "/api/v1/phish/exfil",
	}

	html, err := RenderPhishPage("binance", data)
	if err != nil {
		t.Fatalf("RenderPhishPage error: %v", err)
	}

	if len(html) == 0 {
		t.Error("RenderPhishPage returned empty HTML")
	}

	// Check that template variables are rendered
	if !contains(html, "Binance") {
		t.Error("BrandName not rendered in output")
	}
	// ExfilEndpoint is escaped by html/template in JS context
	if !contains(html, "\\/api\\/v1\\/phish\\/exfil") && !contains(html, "/api/v1/phish/exfil") {
		t.Error("ExfilEndpoint not rendered in output")
	}
	if !contains(html, "binance") {
		t.Error("Target not rendered in output")
	}
}

func TestRenderPhishPageAllTargets(t *testing.T) {
	data := PhishData{
		Target:        "test",
		BrandName:     "Test",
		BrandLogo:     "",
		ExfilEndpoint: "/api/v1/phish/exfil",
	}

	targets := []string{"binance", "coinbase", "metamask", "trustwallet", "exodus"}
	for _, target := range targets {
		data.Target = target
		html, err := RenderPhishPage(target, data)
		if err != nil {
			t.Errorf("RenderPhishPage(%s) error: %v", target, err)
			continue
		}
		if len(html) == 0 {
			t.Errorf("RenderPhishPage(%s) returned empty HTML", target)
		}
	}
}

func TestPhishDataStruct(t *testing.T) {
	data := PhishData{
		Target:        "test",
		BrandName:     "Test Brand",
		BrandLogo:     "logo.png",
		ExfilEndpoint: "/exfil",
	}

	if data.Target != "test" {
		t.Error("Target field not set correctly")
	}
	if data.BrandName != "Test Brand" {
		t.Error("BrandName field not set correctly")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
