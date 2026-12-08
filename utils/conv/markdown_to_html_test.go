package conv

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateMarkdownToHTML(t *testing.T) {
	t.Run("heading bold and escaped newline", func(t *testing.T) {
		md := `# Hello World\nThis is **bold** text.`
		html := GenerateMarkdownToHTML(md)

		assert.Contains(t, html, `Hello World<br>This is <strong>bold</strong> text.`)
		assert.Contains(t, html, `<h1 `)
	})

	t.Run("gfm table", func(t *testing.T) {
		md := "| Col1 | Col2 |\n| --- | --- |\n| A | B |"
		html := GenerateMarkdownToHTML(md)

		assert.Contains(t, html, "<table>")
		assert.Contains(t, html, "<th>Col1</th>")
		assert.Contains(t, html, "<td>A</td>")
	})

	t.Run("empty string", func(t *testing.T) {
		html := GenerateMarkdownToHTML("")
		assert.Equal(t, "", html)
	})
}
