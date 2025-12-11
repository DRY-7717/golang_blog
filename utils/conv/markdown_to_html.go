package conv

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

func GenerateMarkdownToHTML(markdown string) string {

	markdown = strings.ReplaceAll(markdown, `\n\n`, "<br>")

	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,         // GitHub Flavored Markdown
			extension.Typographer, // Smart quotes, dashes, etc
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(), // Auto generate IDs untuk heading
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(), // Convert \n jadi <br> (PENTING!)
			html.WithXHTML(),     // Output XHTML compliant
			html.WithUnsafe(),    // Allow raw HTML jika ada
		),
	)

	var buf bytes.Buffer
	if err := md.Convert([]byte(markdown), &buf); err != nil {
		panic(err)
	}

	return buf.String()
}
