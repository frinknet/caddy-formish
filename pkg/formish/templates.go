package formish

import (
	"html/template"

	"github.com/caddyserver/caddy/v2"
	formish "github.com/frinknet/goldmark-formish"
)

func init() {
	caddy.RegisterModule(TemplateFunctions{})
}

// TemplateFunctions adds the {{ formish }} action to the templates handler.
//
//	templates {
//		extensions {
//			formish
//		}
//	}
//
// Then, in a template:
//
//	{{ formish "# Hello\n\n!#contact.form POST /contact\n#name: Your name\n!/#" }}
type TemplateFunctions struct{}

// CaddyModule returns the Caddy module information.
func (TemplateFunctions) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.templates.functions.formish",
		New: func() caddy.Module { return new(TemplateFunctions) },
	}
}

// Provision validates the template extension configuration.
func (t *TemplateFunctions) Provision(_ caddy.Context) error {
	return nil
}

// Validate validates the template extension configuration.
func (t *TemplateFunctions) Validate() error {
	return nil
}

// CustomTemplateFunctions implements the templates.CustomFunctions interface.
func (t *TemplateFunctions) CustomTemplateFunctions() template.FuncMap {
	return template.FuncMap{
		"formish": t.funcFormish,
	}
}

// funcFormish renders {{ formish source }}. The source may mix formish blocks
// with plain markdown; goldmark-formish renders both in one pass.
func (t *TemplateFunctions) funcFormish(source string) (template.HTML, error) {
	out, err := formish.Render([]byte(source))
	if err != nil {
		return "", err
	}
	return template.HTML(out), nil
}
