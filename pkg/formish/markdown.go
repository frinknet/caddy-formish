package formish

import formish "github.com/frinknet/goldmark-formish"

// RenderMarkdown renders formish/markdown source to HTML with goldmark-formish.
// Formish blocks are delimited by !#open/!/#close markers; everything else is
// rendered as ordinary markdown.
func RenderMarkdown(source string) (string, error) {
	out, err := formish.Render([]byte(source))
	if err != nil {
		return "", err
	}
	return string(out), nil
}
