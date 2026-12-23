package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsCompressible(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		want        bool
	}{
		{
			name:        "#1 JSON",
			contentType: "application/json",
			want:        true,
		},
		{
			name:        "#2 JSON with charset",
			contentType: "application/json; charset=utf-8",
			want:        true,
		},
		{
			name:        "#3 plain text",
			contentType: "text/plain",
			want:        true,
		},
		{
			name:        "#4 plain text with charset",
			contentType: "text/plain; charset=utf-8",
			want:        true,
		},
		{
			name:        "#5 HTML",
			contentType: "text/html",
			want:        true,
		},
		{
			name:        "#6 HTML with charset",
			contentType: "text/html; charset=utf-8",
			want:        true,
		},
		{
			name:        "#7 image",
			contentType: "image/png",
			want:        false,
		},
		{
			name:        "#8 XML",
			contentType: "application/xml",
			want:        false,
		},
		{
			name:        "#9 empty content type",
			contentType: "",
			want:        false,
		},
		{
			name:        "#10 invalid content type",
			contentType: "invalid content type",
			want:        false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := isCompressible(test.contentType)

			assert.Equal(t, test.want, got)
		})
	}
}
