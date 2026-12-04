package glrender

import (
	"testing"

	"github.com/sixnineone/meui/graphics/textshape"
)

func TestVisualRunOrderReversesRTL(t *testing.T) {
	runs := []textshape.Run{
		{Text: "a", Direction: textshape.RTL, Level: 1},
		{Text: "b", Direction: textshape.RTL, Level: 1},
		{Text: "c", Direction: textshape.RTL, Level: 1},
	}
	got := visualRunOrder(runs)
	if got[0].Text != "c" || got[1].Text != "b" || got[2].Text != "a" {
		t.Fatalf("visual order = %q%q%q", got[0].Text, got[1].Text, got[2].Text)
	}
}

func TestVisualRunOrderLeavesLTR(t *testing.T) {
	runs := []textshape.Run{{Text: "a", Level: 0}, {Text: "b", Level: 0}}
	got := visualRunOrder(runs)
	if got[0].Text != "a" || got[1].Text != "b" {
		t.Fatalf("visual order = %q%q", got[0].Text, got[1].Text)
	}
}
