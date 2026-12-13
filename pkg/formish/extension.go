package formish

import (
	"encoding/json"

	"github.com/caddyserver/caddy/v2"
	formishext "github.com/frinknet/goldmark-formish/pkg/extender"
	"github.com/yuin/goldmark"
)

// formishExtension adapts goldmark-formish into the goldmark.extensions
// namespace so the markdown template function can render formish blocks
// alongside ordinary markdown. It implements the MarkdownExtension interface.
//
// Register a module under `goldmark.extensions.formish` and list it under the
// `markdown { extension ... }` subdirective of the templates handler:
//
//	templates {
//		markdown {
//			extension formish {}
//		}
//	}
//
// Then {{ markdown }} renders sources that mix formish blocks and plain
// markdown in a single pass.
type formishExtension struct{}

// CaddyModule returns the Caddy module information.
func (formishExtension) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "goldmark.extensions.formish",
		New: func() caddy.Module { return new(formishExtension) },
	}
}

// Provision validates the extension configuration.
func (formishExtension) Provision(caddy.Context) error { return nil }

// Extend mutates md to add goldmark-formish's formish block parser and
// renderer, so formish blocks delimited by !#open/!/#close render within
// ordinary markdown.
func (formishExtension) Extend(md goldmark.Markdown, _ json.RawMessage) error {
	(&formishext.Extender{}).Extend(md)
	return nil
}

func init() {
	caddy.RegisterModule(formishExtension{})
}
