package renderer

import (
	"strings"
	"testing"

	"github.com/codehakase/md/internal/theme"
)

func TestOrderedListStart(t *testing.T) {
	tm := theme.NewWithBackground(theme.BackgroundDark)
	r := New(tm)
	for _, tt := range []struct {
		name, input string
		markers     []string
	}{
		{"default", "1. first\n1. second", []string{"1.", "2."}},
		{"zero", "0. first\n1. second", []string{"0.", "1."}},
		{"nested", "3. outer\n\n   8. inner\n   9. next\n\n4. last", []string{"3.", "8.", "9.", "4."}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := r.RenderContent([]byte(tt.input), nil)
			if err != nil {
				t.Fatal(err)
			}
			remaining := got
			for _, marker := range tt.markers {
				_, rest, found := strings.Cut(remaining, tm.Style(marker, theme.OrderedList))
				if !found {
					t.Fatalf("want markers %v in order, got %q", tt.markers, got)
				}
				remaining = rest
			}
		})
	}
}
