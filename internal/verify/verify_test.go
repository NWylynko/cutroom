package verify

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/NWylynko/cutroom/internal/render"
)

// Sign convention: render audio late by d samples → +d; early → −d. (It was inverted once:
// a planted 100 ms delay read as −100.)
func TestXcorrSignLateIsPositive(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	src := make([]float64, 20000)
	for i := range src {
		src[i] = rng.NormFloat64()
	}
	maxLag, win, centre := 2400, 8000, 10000
	ref := src[centre-win/2-maxLag : centre+win/2+maxLag]
	for _, d := range []int{800, -800, 0} {
		// the render plays, at the moment mapped to source `centre`, source content from centre-d
		seg := src[centre-d-win/2 : centre-d+win/2]
		if lag, c := xcorr(seg, ref, maxLag); lag != d || c < 0.999 {
			t.Errorf("render late by %d samples: got lag %d (corr %.3f)", d, lag, c)
		}
	}
}

// r15 friction: a word WARN must say where in the source to listen, as a command that runs.
func TestListenFixGivesSourceTime(t *testing.T) {
	m := &render.Manifest{FPS: "30", Segments: []render.MSeg{
		{ID: "s1", Source: "talk", In: 0.5, Out: 3.9, OutStart: 0, Frames: 102},
		{ID: "s7", Source: "talk", In: 25.8, Out: 28.0, OutStart: 11.0, Frames: 66, Audio: "mic"},
	}}
	f := listenFix(m, "out/final.mp4", 11.12)
	for _, want := range []string{"`cutroom listen 25.42-26.42 --source talk`", "talk at 0:25.920", "in s7",
		"`cutroom listen out/final.mp4 10.62-11.62`", "comes from mic"} {
		if !strings.Contains(f, want) {
			t.Fatalf("missing %q in %q", want, f)
		}
	}
	if f := listenFix(m, "out/final.mp4", 1.0); strings.Contains(f, "comes from") || !strings.Contains(f, "--source talk") {
		t.Fatalf("same-source segment: %q", f)
	}
}
