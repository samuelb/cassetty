package ui

import (
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestBlocks(t *testing.T) {
	for mask, want := range map[int]block{
		0b00000000: {" ", false},
		0b11111111: {"█", false},
		0b01010101: {"▌", false},
		0b00001111: {"▀", false},
		0b11000000: {"▂", false},
		0b00000011: {"▆", true},
		0b00111111: {"▂", true},
		0b10000000: {" ", false}, // a lone dot leaves no ear on a pack
	} {
		if got := blocks[mask]; got != want {
			t.Errorf("blocks[%08b] = %v, want %v", mask, got, want)
		}
	}
}

// The reels are to show in every terminal: with the blocks that fonts have
// always had, and braille.
func TestReelsUseCommonGlyphs(t *testing.T) {
	m := newTestModel(t, t.TempDir())
	eachReelWindow(t, func(cols, rows int, _ reels) {
		for _, line := range m.reelWindow(cols, rows) {
			for _, r := range ansi.Strip(line) {
				if r != ' ' && (r < 0x2580 || r > 0x259F) && (r < 0x2800 || r > 0x28FF) {
					t.Fatalf("%dx%d: %q (%U) is not in every font", cols, rows, r, r)
				}
			}
		}
	})
}

func TestPacksAreSymmetric(t *testing.T) {
	across := strings.NewReplacer("▘", "▝", "▝", "▘", "▖", "▗", "▗", "▖", "▌", "▐", "▐", "▌",
		"▞", "▚", "▚", "▞", "▛", "▜", "▜", "▛", "▙", "▟", "▟", "▙")
	down := strings.NewReplacer("▘", "▖", "▖", "▘", "▝", "▗", "▗", "▝", "▀", "▄", "▄", "▀",
		"▞", "▚", "▚", "▞", "▛", "▙", "▙", "▛", "▜", "▟", "▟", "▜", "▂", "▆", "▆", "▂")
	for r := 3.0; r < 16; r += 0.1 {
		// The block of the cell whose first dot is x, y from the middle of
		// four dots at the centre of a pack.
		at := func(x, y int) block {
			mask := 0
			for i := range 8 {
				if math.Hypot(float64(x+i%2)+0.5, float64(y+i/2)+0.5) <= r {
					mask |= 1 << i
				}
			}
			return blocks[mask]
		}
		for y := -18; y < 18; y++ {
			for x := -18; x < 18; x++ {
				b := at(x, y)
				if got, want := at(-2-x, y), (block{across.Replace(b.glyph), b.inverse}); got != want {
					t.Fatalf("radius %.1f: %v at %d,%d, but %v across from it", r, b, x, y, got)
				}
				rows := b.glyph == "▂" || b.glyph == "▆"
				if got, want := at(x, -4-y), (block{down.Replace(b.glyph), b.inverse != rows}); got != want {
					t.Fatalf("radius %.1f: %v at %d,%d, but %v below it", r, b, x, y, got)
				}
			}
		}
	}
}

// The windows of all cassette sizes the layout makes.
func eachReelWindow(t *testing.T, f func(cols, rows int, g reels)) {
	for _, h := range []int{9, 11, 13} {
		for w := 34; w <= 50; w++ {
			lw := w - 4
			cols, rows := lw-2*max(3, lw/7), h-6
			f(cols, rows, reelGeometry(cols, rows))
		}
	}
}

func TestReelsAreSymmetric(t *testing.T) {
	eachReelWindow(t, func(cols, rows int, g reels) {
		dw := float64(cols * 2)
		half := func(v float64) bool { return v-math.Floor(v) == 0.5 }
		if !half(g.cxL) || !half(g.cy) {
			t.Errorf("%dx%d: the reels turn about %v,%v, not the middle of four dots", cols, rows, g.cxL, g.cy)
		}
		if g.cxR != dw-1-g.cxL {
			t.Errorf("%dx%d: the right reel at %v does not mirror the left at %v", cols, rows, g.cxR, g.cxL)
		}
		if q := (dw - 1) * 0.25; math.Abs(g.cxL-q) > 1 {
			t.Errorf("%dx%d: the left reel at %v is more than a dot from %v", cols, rows, g.cxL, q)
		}
	})
}

func TestHubLiesOnTheEmptyPack(t *testing.T) {
	eachReelWindow(t, func(cols, rows int, g reels) {
		if reach := ringReach(g.cxL, g.cy, g.hubR); g.rMin < reach {
			t.Errorf("%dx%d: the cells of the hub reach %.2f, beyond the empty pack of %.2f", cols, rows, reach, g.rMin)
		}
		if g.rMax <= g.rMin {
			t.Errorf("%dx%d: a full pack of %.2f is no larger than an empty one of %.2f", cols, rows, g.rMax, g.rMin)
		}
		for _, r := range []float64{g.rMin, g.rMax} {
			if unNubbed(r) != r {
				t.Errorf("%dx%d: a pack of %.2f ends in a nub", cols, rows, r)
			}
		}
	})
}
