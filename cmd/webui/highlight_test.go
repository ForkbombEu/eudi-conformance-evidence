package webui

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

var markupTag = regexp.MustCompile(`<[^>]*>`)

func TestHighlightJSONColoursTokensLikeShiki(t *testing.T) {
	input := "{\n  \"k\\\"<\": \"<script>\\u00e9\",\n  \"n\": -1.5e3,\n  \"b\": [true, null],\n  \"o\": {}\n}"
	got := string(highlightJSON(input))

	for _, want := range []string{
		`<span class="json-punctuation">"</span><span class="json-key">k<span class="json-escape">\"</span>&lt;</span><span class="json-punctuation">"</span><span class="json-punctuation">:</span>`,
		`<span class="json-string">"&lt;script&gt;<span class="json-escape">\u00e9</span>"</span>`,
		`<span class="json-literal">-1.5e3</span>`,
		`<span class="json-punctuation">[</span><span class="json-literal">true</span><span class="json-punctuation">,</span> <span class="json-literal">null</span><span class="json-punctuation">],</span>`,
		`<span class="json-punctuation">{}</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("highlighted JSON lacks %s\n%s", want, got)
		}
	}
	if strings.Contains(got, "<script>") {
		t.Fatalf("highlighted JSON leaked raw markup: %s", got)
	}
	if text := html.UnescapeString(markupTag.ReplaceAllString(got, "")); text != input {
		t.Fatalf("highlighted text = %q, want %q", text, input)
	}
}

func TestHighlightJSONEscapesTextThatIsNotJSON(t *testing.T) {
	input := `oops <b>"unterminated \`
	got := string(highlightJSON(input))
	if strings.Contains(got, "<b>") {
		t.Fatalf("highlighted text leaked raw markup: %s", got)
	}
	if text := html.UnescapeString(markupTag.ReplaceAllString(got, "")); text != input {
		t.Fatalf("highlighted text = %q, want %q", text, input)
	}
}
