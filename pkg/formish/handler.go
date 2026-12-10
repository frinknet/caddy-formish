package formish

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(Handler{})
}

// Handler serves formish/markdown sources as rendered HTML. It is intended to
// sit in a route ahead of file_server: requests it recognizes are answered
// here, everything else passes through.
type Handler struct {
	// Type is auto, formish, or markdown. Default: auto.
	Type string `json:"type,omitempty"`

	// Path restricts the handler to an exact path, a prefix ending in "/", or a
	// glob. When empty, the type decides: formish serves *.formish and
	// markdown serves *.md/*.markdown.
	Path string `json:"path,omitempty"`

	// Root is the directory sources are read from. Default: {http.vars.root}.
	Root string `json:"root,omitempty"`

	Config
}

// CaddyModule returns the Caddy module information.
func (Handler) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.formish",
		New: func() caddy.Module { return new(Handler) },
	}
}

// Provision sets defaults and validates the handler.
func (h *Handler) Provision(_ caddy.Context) error {
	if h.Type == "" {
		h.Type = TypeAuto
	}
	h.Type = NormalizeType(h.Type)
	if !SupportedType(h.Type) {
		return fmt.Errorf("unsupported formish type %q", h.Type)
	}
	if h.Root == "" {
		h.Root = "{http.vars.root}"
	}
	return h.Config.Validate()
}

// Validate validates the handler configuration.
func (h *Handler) Validate() error {
	if !SupportedType(h.Type) {
		return fmt.Errorf("unsupported formish type %q", h.Type)
	}
	return h.Config.Validate()
}

// ServeHTTP serves the matching request or passes it to the next handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	if !h.matches(r.URL.Path) {
		return next.ServeHTTP(w, r)
	}

	filename := h.filename(r)
	data, err := os.ReadFile(filename)
	if err != nil {
		return next.ServeHTTP(w, r)
	}

	out, err := RenderMarkdown(string(data))
	if err != nil {
		return caddyhttp.Error(http.StatusInternalServerError, err)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, err = w.Write([]byte(out))
	return err
}

func (h *Handler) matches(reqPath string) bool {
	if h.Path != "" {
		if strings.HasSuffix(h.Path, "/") {
			return strings.HasPrefix(reqPath, h.Path)
		}
		if strings.ContainsAny(h.Path, "*?[") {
			ok, _ := path.Match(h.Path, reqPath)
			return ok
		}
		return reqPath == h.Path
	}

	switch h.Type {
	case TypeMarkdown:
		return IsMarkdownPath(reqPath)
	default:
		return IsFormishPath(reqPath)
	}
}

func (h *Handler) filename(r *http.Request) string {
	root := h.Root
	if repl, ok := r.Context().Value(caddy.ReplacerCtxKey).(*caddy.Replacer); ok {
		root = repl.ReplaceAll(root, "")
	}
	return caddyhttp.SanitizedPathJoin(root, r.URL.Path)
}

// RenderStandalone renders one source document as a standalone HTML document.
func RenderStandalone(ctx context.Context, source string) (string, error) {
	_ = ctx
	out, err := RenderMarkdown(source)
	if err != nil {
		return "", err
	}
	return "<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"></head><body>" + out + "</body></html>\n", nil
}
