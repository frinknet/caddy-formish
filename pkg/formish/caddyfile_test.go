package formish

import (
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
)

func TestHandlerUnmarshalCaddyfile(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   string
		want Handler
	}{
		{
			name: "default",
			in:   "formish auto",
			want: Handler{Type: "auto"},
		},
		{
			name: "type and path",
			in:   "formish formish /docs/",
			want: Handler{Type: "formish", Path: "/docs/"},
		},
		{
			name: "block options",
			in: `formish markdown {
				root /srv/www
			}`,
			want: Handler{
				Type: "markdown",
				Root: "/srv/www",
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var h Handler
			if err := h.UnmarshalCaddyfile(caddyfile.NewTestDispenser(tt.in)); err != nil {
				t.Fatalf("UnmarshalCaddyfile() error = %v", err)
			}
			if h.Type != tt.want.Type {
				t.Errorf("Type = %q, want %q", h.Type, tt.want.Type)
			}
			if h.Path != tt.want.Path {
				t.Errorf("Path = %q, want %q", h.Path, tt.want.Path)
			}
			if h.Root != tt.want.Root {
				t.Errorf("Root = %q, want %q", h.Root, tt.want.Root)
			}
		})
	}
}
