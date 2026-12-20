package handlers

import "testing"

func TestCleanHTMLContentDecodesCharacterReferences(t *testing.T) {
	page := `<html><head><title>Tom &amp; Jerry&#39;s &quot;Guide&quot;</title></head>` +
		`<body><p>Use&nbsp;x &lt; 10 &amp;&amp; y &gt; 2 &mdash; caf&eacute; &#x4E2D;&#25991;</p></body></html>`

	title, content := cleanHTMLContent(page)

	if want := `Tom & Jerry's "Guide"`; title != want {
		t.Errorf("title = %q, want %q", title, want)
	}
	if want := "Tom & Jerry's \"Guide\" Use\u00a0x < 10 && y > 2 \u2014 café 中文"; content != want {
		t.Errorf("content = %q, want %q", content, want)
	}
}
