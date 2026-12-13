package formish

import (
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/yuin/goldmark"
	extension "github.com/yuin/goldmark/extension"
)

func TestFormishExtensionRegistered(t *testing.T) {
	mods := caddy.GetModules("goldmark.extensions")
	var found bool
	for _, m := range mods {
		if m.ID == "goldmark.extensions.formish" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("goldmark.extensions.formish not registered, got %v", mods)
	}
}

func TestFormishExtensionRendersMixedSource(t *testing.T) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
	)
	if err := (&formishExtension{}).Extend(md, nil); err != nil {
		t.Fatalf("Extend: %v", err)
	}

	source := "# Hello\n\n!#contact.form POST /contact\n\n#name: Your name\n\n!/#\n\n# Goodbye\n"
	var buf strings.Builder
	if err := md.Convert([]byte(source), &buf); err != nil {
		t.Fatalf("Convert: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, `<form id="contact" class="form" method="POST" action="/contact"`) {
		t.Errorf("form not rendered:\n%s", out)
	}
	if !strings.Contains(out, "Your name") {
		t.Errorf("form field label missing:\n%s", out)
	}
	if !strings.Contains(out, "<h1") {
		t.Errorf("markdown headings not rendered:\n%s", out)
	}
}
