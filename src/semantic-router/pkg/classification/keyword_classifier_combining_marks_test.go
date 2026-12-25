package classification

import (
	"testing"

	"github.com/vllm-project/semantic-router/src/semantic-router/pkg/config"
)

// A combining mark belongs to the letter before it, so a literal keyword in a
// spaced script must not match a word that only shares its base letters:
// Hindi "कम" (less) is not a word of "कमी" (shortage) or "कीमत" (price), and
// "cafe" is not a word of a decomposed "café".
func TestKeywordClassifierLiteralBoundariesCombiningMarks(t *testing.T) {
	for _, tc := range []struct {
		word, text string
		match      bool
	}{
		{"कम", "पानी की कमी है", false},
		{"मत", "इसकी कीमत क्या है", false},
		{"cafe", "a cafe\u0301 nearby", false},
		{"cafe\u0301", "a cafe\u0301 nearby", true},
		{"कम", "यह कम है", true},
		{"कमी", "पानी की कमी है", true},
		{"कीमत", "इसकी कीमत क्या है", true},
	} {
		t.Run(tc.word+"/"+tc.text, func(t *testing.T) {
			c, err := NewKeywordClassifier([]config.KeywordRule{{Name: "selected", Operator: "OR", Keywords: []string{tc.word}}})
			if err != nil {
				t.Fatal(err)
			}
			name, _, err := c.Classify(tc.text)
			if err != nil {
				t.Fatal(err)
			}
			if got := name == "selected"; got != tc.match {
				t.Errorf("keyword %q in %q: matched = %v, want %v", tc.word, tc.text, got, tc.match)
			}
		})
	}
}
