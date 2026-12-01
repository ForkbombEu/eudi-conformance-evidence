package webui

import (
	"html/template"
	"strings"
)

// escapeText escapes the characters that are significant in an element's text, so
// JSON quotes stay literal and the markup stays small.
var escapeText = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").WriteString

// highlightJSON renders JSON text as token spans that app.css colours with the
// Catppuccin Frappé palette, matching the tokens Shiki's json grammar produces under
// the catppuccin-frappe theme (DESIGN.md §6 JSON and code output). Shiki colours
// through inline styles, which the page's Content-Security-Policy refuses, so the
// tokens carry classes instead. Every piece of text is HTML-escaped; text that is not
// JSON passes through uncoloured.
func highlightJSON(text string) template.HTML {
	var out strings.Builder
	out.Grow(len(text) * 2)
	for i := 0; i < len(text); {
		switch c := text[i]; {
		case c == '"':
			end := stringEnd(text, i)
			if isObjectKey(text, end) { // a key is always terminated: a colon follows it
				span(&out, "json-punctuation", `"`)
				out.WriteString(`<span class="json-key">`)
				writeStringBody(&out, text[i+1:end-1])
				out.WriteString(`</span>`)
				span(&out, "json-punctuation", `"`)
			} else {
				out.WriteString(`<span class="json-string">`)
				writeStringBody(&out, text[i:end])
				out.WriteString(`</span>`)
			}
			i = end
		case strings.IndexByte("{}[],:", c) >= 0:
			end := scan(text, i, func(b byte) bool { return strings.IndexByte("{}[],:", b) >= 0 })
			span(&out, "json-punctuation", text[i:end])
			i = end
		case c == '-' || isDigit(c):
			end := scan(text, i, func(b byte) bool { return isDigit(b) || strings.IndexByte("+-.eE", b) >= 0 })
			span(&out, "json-literal", text[i:end])
			i = end
		case c >= 'a' && c <= 'z':
			end := scan(text, i, func(b byte) bool { return b >= 'a' && b <= 'z' })
			if word := text[i:end]; word == "true" || word == "false" || word == "null" {
				span(&out, "json-literal", word)
			} else {
				out.WriteString(word)
			}
			i = end
		default:
			end := scan(text, i, func(b byte) bool {
				return b != '"' && b != '-' && !isDigit(b) && !(b >= 'a' && b <= 'z') && strings.IndexByte("{}[],:", b) < 0
			})
			_, _ = escapeText(&out, text[i:end])
			i = end
		}
	}
	return template.HTML(out.String())
}

// stringEnd returns the index just past the string literal opening at start, or the
// end of text when the literal is unterminated.
func stringEnd(text string, start int) int {
	for i := start + 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return len(text)
}

// isObjectKey reports whether the next non-space character after a string is a colon.
func isObjectKey(text string, end int) bool {
	rest := strings.TrimLeft(text[end:], " \t\r\n")
	return rest != "" && rest[0] == ':'
}

// writeStringBody escapes a string literal's text, wrapping each escape sequence.
func writeStringBody(out *strings.Builder, body string) {
	for {
		i := strings.IndexByte(body, '\\')
		if i < 0 || i == len(body)-1 {
			_, _ = escapeText(out, body)
			return
		}
		_, _ = escapeText(out, body[:i])
		width := 2
		if body[i+1] == 'u' {
			width = min(6, len(body)-i)
		}
		span(out, "json-escape", body[i:i+width])
		body = body[i+width:]
	}
}

func span(out *strings.Builder, class, text string) {
	out.WriteString(`<span class="`)
	out.WriteString(class)
	out.WriteString(`">`)
	_, _ = escapeText(out, text)
	out.WriteString(`</span>`)
}

func scan(text string, start int, keep func(byte) bool) int {
	end := start + 1
	for end < len(text) && keep(text[end]) {
		end++
	}
	return end
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
