package formish

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHandlerServeHTTPUnknownType(t *testing.T) {
	if SupportedType("weird") {
		t.Error("SupportedType(\"weird\") = true, want false")
	}
}

type passThrough struct{}

func (passThrough) ServeHTTP(http.ResponseWriter, *http.Request) error {
	return nil
}
func TestHandlerMatches(t *testing.T) {
	cases := []struct {
		name string
		h    Handler
		path string
		want bool
	}{
		{name: "auto formish", h: Handler{Type: "auto"}, path: "/a.formish", want: true},
		{name: "auto markdown", h: Handler{Type: "auto"}, path: "/a.md", want: false},
		{name: "markdown md", h: Handler{Type: "markdown"}, path: "/a.md", want: true},
		{name: "formish md", h: Handler{Type: "formish"}, path: "/a.md", want: false},
		{name: "exact path", h: Handler{Path: "/x.formish"}, path: "/x.formish", want: true},
		{name: "prefix path", h: Handler{Path: "/x/"}, path: "/x/a.formish", want: true},
		{name: "glob path", h: Handler{Path: "*.formish"}, path: "a.formish", want: true},
		{name: "no match", h: Handler{Type: "auto"}, path: "/a.txt", want: false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.h.matches(tt.path); got != tt.want {
				t.Errorf("matches(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestHandlerServeHTTP(t *testing.T) {
	h := &Handler{Type: "formish", Root: t.TempDir()}
	writeFile(t, h.Root+"/hello.formish", "# Hello\n\n!#signup.form POST /signup\n#email: Your email\n!/#\n")

	req := httptest.NewRequest(http.MethodGet, "/hello.formish", nil)
	rec := httptest.NewRecorder()
	if err := h.ServeHTTP(rec, req, passThrough{}); err != nil {
		t.Fatalf("ServeHTTP error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "signup") {
		t.Error("body missing form content:\n" + body)
	}
	if !strings.Contains(body, "Your email") {
		t.Error("body missing field label:\n" + body)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
}
