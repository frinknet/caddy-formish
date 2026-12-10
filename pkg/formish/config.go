// Package formish integrates goldmark-formish into Caddy.
//
// It exposes two surfaces:
//
//   - an HTTP handler directive (http.handlers.formish) that serves formish
//     and markdown sources as rendered HTML;
//   - a template extension (http.handlers.templates.functions.formish) that
//     provides the {{ formish }} action.
package formish

import (
	"path"
	"strings"
)

const (
	// TypeAuto detects the content type from the file extension.
	TypeAuto = "auto"
	// TypeFormish renders a formish source document.
	TypeFormish = "formish"
	// TypeMarkdown renders a plain markdown document.
	TypeMarkdown = "markdown"
)

// Config holds the rendering options shared by the handler and the template
// extension.
type Config struct {
	// Root is the directory sources are read from. Default: {http.vars.root}.
	Root string `json:"root,omitempty"`
}

// Validate checks the configuration values.
func (c *Config) Validate() error {
	return nil
}

// IsFormishPath reports whether p has a formish source extension.
func IsFormishPath(p string) bool {
	return strings.ToLower(path.Ext(p)) == ".formish"
}

// IsMarkdownPath reports whether p has a markdown source extension.
func IsMarkdownPath(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

// IsFormishMarkdownPath reports whether p is a formish or markdown source.
func IsFormishMarkdownPath(p string) bool {
	return IsFormishPath(p) || IsMarkdownPath(p)
}

// SupportedType reports whether t is auto, formish, or markdown.
func SupportedType(t string) bool {
	switch NormalizeType(t) {
	case TypeAuto, TypeFormish, TypeMarkdown:
		return true
	}
	return false
}

// NormalizeType lowercases and trims a content type.
func NormalizeType(t string) string {
	return strings.ToLower(strings.TrimSpace(t))
}

// DetectType picks a content type from the file path.
func DetectType(filePath string) string {
	switch strings.ToLower(path.Ext(filePath)) {
	case ".formish":
		return TypeFormish
	case ".md", ".markdown":
		return TypeMarkdown
	}
	return TypeFormish
}
