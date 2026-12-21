package renderer

import (
	"testing"

	"github.com/codehakase/md/internal/theme"
)

func TestParagraphLineBreaks(t *testing.T) {
	r := New(theme.NewWithBackground(theme.BackgroundDark))
	for _, tt := range []struct {
		name, input, want string
	}{
		{"soft", "First line\nsecond line.", "First line second line.\n"},
		{"two spaces", "First line  \nsecond line.", "First line\nsecond line.\n"},
		{"backslash", "First line\\\nsecond line.", "First line\nsecond line.\n"},
		{"mixed", "one\ntwo  \nthree\nfour", "one two\nthree four\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := r.RenderContent([]byte(tt.input), nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
