package speech

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NWylynko/cutroom/internal/deps"
)

func TestParseWhisperMergesTokensAndPunctuation(t *testing.T) {
	js := `{"transcription":[{"tokens":[
	 {"text":"[_BEG_]","offsets":{"from":0,"to":0},"p":1,"t_dtw":-1},
	 {"text":" Hi","offsets":{"from":0,"to":180},"p":0.9,"t_dtw":82},
	 {"text":",","offsets":{"from":180,"to":360},"p":0.9,"t_dtw":140},
	 {"text":" I","offsets":{"from":810,"to":890},"p":0.8,"t_dtw":166},
	 {"text":"'m","offsets":{"from":890,"to":960},"p":0.6,"t_dtw":172},
	 {"text":" server","offsets":{"from":3690,"to":4100},"p":0.9,"t_dtw":388},
	 {"text":".","offsets":{"from":6340,"to":6380},"p":0.9,"t_dtw":566}]}]}`
	ws, err := parseWhisper([]byte(js))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range ws {
		got = append(got, w.Text)
	}
	if strings.Join(got, "|") != "Hi,|I'm|server." {
		t.Fatalf("words %v", got)
	}
	// punctuation must not stretch "server." over the following pause
	if ws[2].End != 4.1 || ws[2].Start != 3.88 || !ws[2].DTW {
		t.Fatalf("server timing %+v", ws[2])
	}
}

func TestParseWhisperDropsAnnotations(t *testing.T) {
	js := `{"transcription":[{"tokens":[
	 {"text":" ready","offsets":{"from":0,"to":100},"p":0.9,"t_dtw":5},
	 {"text":".","offsets":{"from":100,"to":110},"p":0.9,"t_dtw":10},
	 {"text":" [","offsets":{"from":200,"to":210},"p":0.9,"t_dtw":20},
	 {"text":"BL","offsets":{"from":210,"to":220},"p":0.9,"t_dtw":21},
	 {"text":"ANK_AUDIO]","offsets":{"from":220,"to":230},"p":0.9,"t_dtw":22},
	 {"text":" (music)","offsets":{"from":300,"to":310},"p":0.9,"t_dtw":30},
	 {"text":" Yes","offsets":{"from":400,"to":500},"p":0.9,"t_dtw":40}]}]}`
	ws, _ := parseWhisper([]byte(js))
	var got []string
	for _, w := range ws {
		got = append(got, w.Text)
	}
	if strings.Join(got, "|") != "ready.|Yes" {
		t.Fatalf("annotations leaked: %v", got)
	}
}

func TestL28_RefineStopsWordsAtPauses(t *testing.T) {
	regions := []Region{{Start: 0.6, End: 4.2}, {Start: 6.3, End: 9.2}}
	raw := []RawWord{{Text: "Hi", Start: 0.82}, {Text: "server.", Start: 3.88, End: 6.3}, {Text: "The", Start: 6.38}, {Text: "end.", Start: 8.9}}
	ws := refine(raw, regions)
	if ws[0].Start != 0.6 {
		t.Errorf("first word of a region should start at the region start, got %.2f", ws[0].Start)
	}
	if ws[1].End != 4.2 {
		t.Errorf("last word of a region must end at the region end, not stretch over the pause: %.2f", ws[1].End)
	}
	if ws[2].Start != 6.3 || ws[3].End != 9.2 {
		t.Errorf("second region words %+v %+v", ws[2], ws[3])
	}
}

func TestRepeatsFindRetake(t *testing.T) {
	var ws []Word
	t0 := 0.0
	for _, s := range strings.Fields("the first thing you need is um the first thing the first thing you need is an old laptop") {
		ws = append(ws, Word{Text: s, Start: t0, End: t0 + 0.3})
		t0 += 0.35
	}
	sus := repeats(ws)
	if len(sus) != 1 || sus[0].Text != "the first thing you need is" || len(sus[0].Related) != 2 {
		t.Fatalf("%+v", sus)
	}
}

// A long retake (> 8 words repeated) is seen through several overlapping n-gram windows; it must be
// reported once, spanning the whole repeated phrase (found on real footage, T3).
func TestL36_LongRetakeReportedOnce(t *testing.T) {
	var ws []Word
	t0 := 0.0
	take := "there is no point replacing a five a month subscription with a ten a month server"
	for _, s := range strings.Fields(take + " so " + take + " instead") {
		ws = append(ws, Word{Text: s, Start: t0, End: t0 + 0.3})
		t0 += 0.35
	}
	sus := repeats(ws)
	if len(sus) != 1 {
		t.Fatalf("want 1 repeat, got %d: %+v", len(sus), sus)
	}
	if sus[0].Text != take || len(sus[0].Related) != 2 {
		t.Fatalf("want the whole take %q ×2, got %q ×%d", take, sus[0].Text, len(sus[0].Related))
	}
}

func TestDiffPassesFindsStumble(t *testing.T) {
	mk := func(s string) []Word {
		var ws []Word
		for i, f := range strings.Fields(s) {
			ws = append(ws, Word{Text: f, Start: float64(i), End: float64(i) + 0.5})
		}
		return ws
	}
	d := DiffPasses(mk("ask your AI agent how to do it"), mk("ask your agent ask your AI agent how to do it"))
	if len(d) != 1 || !strings.Contains(d[0].Detail, "only the disfluency pass") {
		t.Fatalf("%+v", d)
	}
}

func TestSearchMatchesFillerWhenQuoted(t *testing.T) {
	ws := []Word{{Text: "The"}, {Text: "first"}, {Text: "is,"}, {Text: "UM,"}, {Text: "the"}, {Text: "first"}, {Text: "is"}, {Text: "an"}}
	if m := Search(ws, "first is, um"); len(m) != 1 || m[0].First != 1 || m[0].Last != 3 {
		t.Fatalf("quoted filler must disambiguate: %+v", m)
	}
	if m := Search(ws, "first is"); len(m) != 2 {
		t.Fatalf("unquoted: both takes: %+v", m)
	}
}

func TestSearchIgnoresCaseFillersPunctuation(t *testing.T) {
	ws := []Word{{Text: "The"}, {Text: "first"}, {Text: "um,"}, {Text: "thing,"}, {Text: "you"}}
	m := Search(ws, "first thing you")
	if len(m) != 1 || m[0].First != 1 || m[0].Last != 4 {
		t.Fatalf("%+v", m)
	}
}

// End to end on the talk fixture against its ground-truth manifest.
func TestL28_FixturePhrasesMatchGroundTruth(t *testing.T) {
	fix := filepath.Join("..", "..", "evals", "work", "fixtures")
	src := filepath.Join(fix, "talk.mp4")
	model, _ := deps.FindModel()
	if _, err := os.Stat(src); err != nil || model == "" {
		t.Skip("needs fixtures and a whisper model")
	}
	var man struct {
		Lines []struct {
			Say        string
			Tag        string
			Start, End float64
			Burst      bool
		}
	}
	b, _ := os.ReadFile(filepath.Join(fix, "talk.json"))
	json.Unmarshal(b, &man)
	tr, _, err := Transcribe("talk", src, 0, 30, Key(1, time.Now(), model, 2), Options{Model: model, Passes: 2, CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	ph := Phrases(tr.Words, 0.5)
	var said []int
	for i, l := range man.Lines {
		if l.Say != "" {
			said = append(said, i)
		}
	}
	if len(ph) != len(said) {
		t.Fatalf("got %d phrases, want %d (one per spoken line)", len(ph), len(said))
	}
	for k, i := range said {
		l := man.Lines[i]
		if d := ph[k].Start - l.Start; math.Abs(d) > 0.08 {
			t.Errorf("phrase %d starts %.3f, truth %.3f (Δ %+.3f)", k, ph[k].Start, l.Start, d)
		}
		// the TTS file's end includes trailing silence, so speech ends before l.End
		if ph[k].End > l.End+0.05 || ph[k].End < l.End-0.4 {
			t.Errorf("phrase %d ends %.3f, truth (with tail) %.3f", k, ph[k].End, l.End)
		}
	}
	var sound, repeat bool
	for _, s := range tr.Suspects {
		for _, l := range man.Lines {
			if l.Burst && s.Kind == "sound" && s.Start >= l.Start && s.End <= l.End {
				sound = true
			}
		}
		if s.Kind == "repeat" && strings.Contains(s.Text, "first thing") {
			repeat = true
		}
	}
	if !sound || !repeat {
		t.Errorf("suspects missing (sound=%v repeat=%v): %+v", sound, repeat, tr.Suspects)
	}
}

// L28: breaths (short, well below speech) are not suspects; coughs, bumps and skipped words are.
// Levels from real footage (T3 deploy excerpt, speech −24 dB) and the fixture (speech −16 dB).
func TestL28_BreathIsNotASoundSuspect(t *testing.T) {
	for _, c := range []struct {
		peak, speech, dur float64
		breath            bool
	}{
		{-42, -24, 0.11, true},  // real breath, 18 dB below speech
		{-39, -24, 0.14, true},  // real breath, 15 dB below
		{-31, -24, 0.33, false}, // real: loud, right after a word — keep as a suspect
		{-35, -16, 0.33, true},  // fixture breath
		{-21, -16, 0.32, false}, // fixture bump
		{-42, -24, 1.2, false},  // long: not a breath, worth a listen
	} {
		if got := IsBreath(c.peak, c.speech, c.dur); got != c.breath {
			t.Errorf("IsBreath(%v, %v, %v) = %v, want %v", c.peak, c.speech, c.dur, got, c.breath)
		}
	}
}

func TestSentencesSplitTightEdits(t *testing.T) {
	ws := []Word{{Text: "Hi.", Start: 0, End: 0.3}, {Text: "Then", Start: 0.32, End: 0.5}, {Text: "go,", Start: 0.5, End: 0.8},
		{Text: "finally", Start: 1.0, End: 1.3}, {Text: "done.", Start: 1.3, End: 1.6}}
	if n := len(Phrases(ws, 0.5)); n != 1 {
		t.Fatalf("phrases at 0.5 s: %d, want 1 (tight edit)", n)
	}
	ps := Sentences(ws, 0.15)
	if len(ps) != 3 || ps[0].Last != 0 || ps[1].Last != 2 || ps[1].PauseAfter != 0.2 {
		t.Fatalf("sentences: %+v", ps)
	}
}

func TestAsidesAtSentenceStarts(t *testing.T) {
	ws := []Word{{Text: "Install", Start: 0, End: 0.3}, {Text: "it.", Start: 0.3, End: 0.5},
		{Text: "By", Start: 1, End: 1.1}, {Text: "the", Start: 1.1, End: 1.2}, {Text: "way,", Start: 1.2, End: 1.4},
		{Text: "my", Start: 1.4, End: 1.5}, {Text: "cat.", Start: 1.5, End: 1.8},
		{Text: "Go", Start: 2, End: 2.2}, {Text: "anyway.", Start: 2.2, End: 2.6}}
	as := Asides(ws)
	if len(as) != 1 || as[0].Start != 1 || as[0].End != 1.8 || as[0].Kind != "aside" {
		t.Fatalf("asides: %+v (want only the sentence opening 'By the way')", as)
	}
}

func TestL36_SharedPhraseInFlowingSpeechIsNoRetake(t *testing.T) {
	var ws []Word
	at := 0.0
	for _, w := range strings.Fields("but I wanted to use that for everything not just some services and I had a vision of how I wanted to sort that email") {
		ws = append(ws, Word{Text: w, Start: at, End: at + 0.25})
		at += 0.3
	}
	for _, s := range repeats(ws) {
		t.Errorf("flowing speech that shares %q reported as a retake", s.Text)
	}
	// a broken-off false start still counts
	ws = nil
	at = 0
	for i, w := range strings.Fields("I had an idea, had an idea instead of using one email") {
		ws = append(ws, Word{Text: w, Start: at, End: at + 0.25})
		at += 0.3
		if i == 3 {
			at += 0.6
		}
	}
	if len(repeats(ws)) != 1 {
		t.Errorf("a broken-off \"had an idea\" must still be a retake: %v", repeats(ws))
	}
}

func TestBorrowPunctuationFromTheCamera(t *testing.T) {
	rec := &Transcript{Words: []Word{{Text: "each", Start: 1.0}, {Text: "inbox", Start: 1.3}, {Text: "I", Start: 3.0}, {Text: "couldn't", Start: 3.2}}}
	cam := &Transcript{Words: []Word{{Text: "each", Start: 1.05}, {Text: "inbox.", Start: 1.32}, {Text: "I", Start: 3.02}, {Text: "couldn't", Start: 3.25}}}
	if n := rec.BorrowPunctuation(cam); n != 1 || rec.Words[1].Text != "inbox." {
		t.Errorf("borrowed %d, words %+v", n, rec.Words)
	}
}

func TestVocabKeyAndPrompt(t *testing.T) {
	v := ParseVocab(" OAuth, iCloud;GitHub ,, ")
	if len(v) != 3 || v[1] != "iCloud" {
		t.Fatalf("parsed %q", v)
	}
	if KeyWithVocab("k", nil) != "k" || KeyWithVocab("k", v) == "k" || KeyWithVocab("k", v) == KeyWithVocab("k", v[:2]) {
		t.Errorf("a different word list must give a different transcript key")
	}
	if p := VocabPrompt(v); p != "Glossary: OAuth, iCloud, GitHub." {
		t.Errorf("prompt %q", p)
	}
}

// A slow recogniser must never look hung: a start report, heartbeats while it is silent, then its
// percentages. A fake whisper-cli stands in for the real one.
func TestProgressHeartbeatsAndPercentages(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
of=""
while [ $# -gt 0 ]; do [ "$1" = "-of" ] && of=$2; shift; done
sleep 0.35
echo "whisper_print_progress_callback: progress =  40%" >&2
sleep 0.05
echo "whisper_print_progress_callback: progress = 100%" >&2
printf '{"transcription":[{"tokens":[{"text":" hi","offsets":{"from":0,"to":500},"p":0.9}]}]}' > "$of.json"
`
	if err := os.WriteFile(filepath.Join(dir, "whisper-cli"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	var got []Progress
	o := Options{Model: "ggml-x.bin", Passes: 1, Heartbeat: 100 * time.Millisecond, Progress: func(p Progress) { got = append(got, p) }}
	raw, err := whisperPass(o, 1, 1, "in.wav", "", dir)
	if err != nil || len(raw) != 1 || raw[0].Text != "hi" {
		t.Fatalf("words %v, err %v", raw, err)
	}
	beats, pcts := 0, []int{}
	for _, p := range got[1:] {
		if p.Pct < 0 {
			beats++
		} else {
			pcts = append(pcts, p.Pct)
		}
	}
	if got[0].Pct != -1 || got[0].Elapsed != 0 || beats < 2 || len(pcts) != 2 || pcts[0] != 40 || pcts[1] != 100 {
		t.Fatalf("reports %+v (heartbeats %d, percentages %v)", got, beats, pcts)
	}
}
