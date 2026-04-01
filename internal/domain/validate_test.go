package domain_test

import (
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid http URL", input: "http://example.com", wantErr: false},
		{name: "valid https URL", input: "https://example.com", wantErr: false},
		{name: "https with path", input: "https://example.com/page", wantErr: false},
		{name: "https with query", input: "https://example.com/search?q=go", wantErr: false},
		{name: "empty string", input: "", wantErr: true},
		{name: "missing scheme", input: "example.com", wantErr: true},
		{name: "ftp scheme", input: "ftp://example.com", wantErr: true},
		{name: "relative URL", input: "/page/about", wantErr: true},
		{name: "no host", input: "http://", wantErr: true},
		{name: "just text", input: "not a url", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidateURL(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateURL(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err != nil && !tt.wantErr {
				return
			}
			if err != nil && tt.wantErr {
				if err != domain.ErrInvalidURL {
					t.Errorf("ValidateURL(%q) error = %v, want %v", tt.input, err, domain.ErrInvalidURL)
				}
			}
		})
	}
}
