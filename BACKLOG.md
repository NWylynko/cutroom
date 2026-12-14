# BACKLOG

Top = next. Tags: `[friction]` from an eval (quote the agent), `[lesson Lxx]`, `[spec]`.
Move done items to the journal, not here.

## Needs human
- [r86] On a Mac: run `make e2e` and `make grade-selftest` once with `say` fixtures (`rm -rf
  evals/work/fixtures` first). Since journal 86, e2e reads times from the manifests; it has only been
  run on Linux/piper (the loop now runs in a Linux container).
- (none) — name `cutroom` and Apache-2.0 confirmed 2026-11-24; target is the full SPEC v1.

## NOW
- [fixture r15/r90] Piper fixtures: (1) every line is normalised to full scale → recorder.wav
  peaks at 0.0 dBFS (clipping ACTION in init); `--volume 0.5` peaks at −6 dBFS. (2) Piper's noise is
  random per run, so fixtures differ on every build (speech length, "um" heard as "Bum");
  `--noise-scale 0 --noise-w-scale 0` makes lines identical, and with `--length-scale 0.9` whisper
  reads every line verbatim (1.1/1.2 give "an AUX"/"an ox" for Linux). (3) recorder.wav still
  differs between builds: its 1.7 s lead-in `anoisesrc` has no seed. With those settings
  `internal/align` tests failed once — not investigated, and e2e failed on length: at 0.9 the talk
  is ~27 s, so the tighten grader's duration (13–18.5 s, got 11.7) and `listen too long` (recorder
  < 30 s) fail — keep the speech length near say's (lengthen pauses instead). Do: seed every noise
  source, apply (1)+(2), fix align, then e2e and grade-selftest.
- [friction r15, low] transcribe: skip audio-only sources unless asked (`transcribe` with no ids);
  verify guide: say the words check uses the transcript's model; render guide: list HDR tone mapping
  under "handled for you"; say the defaults (H.264 yuv420p bt709 faststart) suit YouTube.
- [linux r85] Grader `tone_mapped` on Linux (zscale+hable reference) doesn't catch a plain matrix
  conversion of HLG on the testsrc fixture (within 10% on saturation and luma range): find a measure
  that separates them (e.g. highlight clipping / mid-grey level), then self-test hdrnaive must FAIL.
- [friction r13, low] `sync`: per-segment residuals before rendering (recorder haiku).
- [friction r13, low] `timeline --joins` with each join's listened level (tighten haiku); .
- [r69] Face box from skin heuristics is rough (warm walls read as skin); a real face detector
  (macOS Vision via a tiny helper, optional) would make framing and overlay-covers-face exact.
- [r68] Variable fonts (SF Pro = SFNS.ttf): pick a weight (`--font "SF Pro@800"`); x/image/opentype
  draws only the default instance — needs a variation-capable rasteriser or instancing.
- [T3 r65] Warn when a title card restates the short's last sentence (gives away the payoff).
- [style] Per-word pop for karaoke captions (each word bumps as it is said), if asked for.
- v1 is golden (2026-11-25, iteration 52): see RELEASE_NOTES.md. Publishing is the maintainer's call.
- export: validate the .otio with the real OpenTimelineIO reader once it can be installed (it isn't
  a declared dependency); today's guarantee is the round-trip tests.
- [friction r11, low] `tighten` could offer the retake/aside cuts in one step (broll, tighten, social).
- [friction r11, low] suggested commands mix output time (`@4.09`) and source time (`--near 6.31`)
  without labels (resume-haiku, pickup-haiku).
- [friction r11, low] `timeline` reprints every open WARN on each call; mark which are new.
- [friction r11, low] av-offset note says "not a lip-sync error" — say what is measured (the edit keeps
  the source's offset), not more (vfr-haiku).
- [friction r11, low] one duration per source across inspect/transcript/edit; no "(was …)" on a fresh
  timeline; `check` prints "-0 ms".
- [friction r11, low] `overlay add` default duration = reading time; `status` names the edit behind an
  inherited warning; `doctor` says how to get a larger whisper model.
## M0 — leftovers
- Fixtures on Linux: espeak-ng is too robotic for whisper; use FIXTURE_TTS=piper (journal 84).

## M1 — perceive

## NEXT
- [friction T3 r50] sec: "the `timeline` header still says 'sound from sec-take1'" after `edit audio mic1/mic2
  --for` — name each take's sound source in the header.
- [friction T3 r50] sec: "camera vs mic word times are in different clocks; I converted by hand" — the
  recorder's transcript view should say that after `edit audio`, `cutroom transcript <camera>` shows
  these same words on the camera's clock (quote those in edits).
- [friction T3 r50] mps: "make `ends-mid-speech` suggest moving a pickup that completes the sentence
  when one exists" (the editor found the earlier take that continues it and moved it to the end).
- [friction T3 r50] started: `transcript --words --from/--to` still capped at 40 lines; a range should
  print in full.
- [friction T3 r50] deploy: "$5 a month" transcribed as "a$5" — normalise currency so check doesn't
  warn on it (seen in r48 and r50).
- [friction r6] Orientation/HDR evidence: "print one explicit 'upright: yes' line backed by an image
  path I can look at" (phone-footage-sonnet; also phone-footage-haiku, hdr-phone-haiku).
- [friction r6] `listen`: mark low-confidence words in the isolated re-transcription (tighten-haiku:
  "a wrong isolated word looks as authoritative as a correct one").
- [friction r6] `check`: per-segment sync values and the offset/VFR handling applied (vfr-sync-haiku).
- [friction r6] timeline: show the words each cut removes (fix-edit-haiku).
- [friction r7] Inherited-edit diagnosis: per sentence kept whole / trimmed / retake / aside (fix-edit ×2).
- [friction r7] HDR: `look --compare` raw vs tone-mapped (hdr-haiku); orientation evidence independent
  of cutroom's own rotation handling (phone-haiku, r6 ×3).
- [friction r5] `edit cut --phrase N` using `cutroom transcript` phrase numbers (tighten-haiku).
- [friction r5] tighten: say which removed suspect sounds were never listened to (vfr-haiku).
- Fixture: add a per-frame marker (frame number box) to talk.mp4 so graders can place frames exactly
  through tone mapping (hdr-phone sync limit is 70 ms because of this).
- Warnings whose text depends on this machine (hdr: tone mapper available?) are frozen into
  cutroom.json at inspect time; recompute `handled`/fix at display time.
- Tone-map timing on 4K: measure render speed of a 60 s 4K HLG excerpt (VideoToolbox) for the
  estimator; zscale path is untested (no zscale in this ffmpeg).
- [friction r4] `edit history` could flag the edit that a timeline warning comes from (fix-edit-sonnet:
  "have `edit history` flag edits that trigger a timeline warning").
- Retake suggestion for 3+ takes: the fix removes only the first kept take; re-warns for the next. Fine,
  but could cut all but the last in one command once `edit cut` accepts several spans.

## M2 — decide/act
- `look`: untagged HD sources are converted with bt601 by ffmpeg but shown as bt709 by players; assume bt709 for untagged ≥720p (in_color_matrix) so `look` matches renders.
- Render: zoom/punch-in filters. Overlay inputs (M4).

## M3 — verify
- `check --frames` full frame-by-frame PSNR vs an overlay-free render once overlays exist (L20, L21).

## M4 — overlays & text
- burned captions: a group can still end on "and"/"is" when the 20-char limit leaves no other
  split ("authentication and | authorization checks"); word-level highlight (karaoke) is not v1.
- captions: line breaks can split an adjective from its noun ("fully | working" on deploy); a
  part-of-speech-free fix would be a small list of common adjective/noun pairs — low priority.

## M5 — multi-source & shorts
- Multi-take timelines (segments from several video sources; sync per take). HDR tone-map path. [L23 L24 L25]

## M6 — interchange & polish
- `export --otio --edl`. README, install, `doctor` on clean PATH. T3 real-footage evals.
