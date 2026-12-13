# AGENTS.md: slopdown

> **[OPEN]** marks something undecided. **[CALL]** marks a decision the assistant made that the owner has not confirmed yet. Resolve or delete these tags as you go.

## 1. What this is

`slopdown` is a fun terminal app that turns your local AI coding-agent logs into a "year with AI" recap: interactive slides in the terminal, plus a shareable PNG card. Tone: parody and self-roast. It is **not** a usage tracker, a cost tool, or a code-quality linter.

Name: `slopdown` (slop + breakdown/countdown). Availability was checked on 2026-12-13: no Homebrew formula or cask is called `slopdown`, and the only other GitHub repository with that name is an unrelated old AngularJS dropdown. **[OPEN]** Check once more right before the first public push. Module path (tentative): `github.com/zikabyte/slopdown`.

## 2. How agents should work in this repo

- Work in small, reviewable steps. One milestone at a time (see section 9). Do not scaffold the whole project unprompted.
- Ask before adding a dependency, restructuring packages, or changing scope.
- Write simple, idiomatic Go. No clever abstractions, no premature generics.
- Prefer the standard library when it is enough.
- Never claim something works without running it (`go build ./...`, `go vet ./...`, `go test ./...`).
- UI work: before coding a slide, describe its visual concept (palette, layout, motion) in a few lines and get the owner's yes. Do not settle for the default look.

## 3. Goals, non-goals, anti-goals

**Goals**

- Funny, shareable recap of a year with AI coding agents.
- **Visual appeal is the main selling point.** Every slide is styled to be as appealing and creative as possible, and each slide has its own visual identity (see 4.1, Visual rule).
- Works offline, reads local logs only.
- One-command install (single binary).

**Non-goals**

- No usage/cost dashboards, no billing accuracy.
- No code-quality scoring of the user's repos.
- No server, no accounts, no telemetry.
- No GUI beyond the terminal and the PNG card.

**Anti-goals (would make this a failure even if it works)**

- Shaming people for using AI. The joke is on the user, never on AI users in general.
- Presenting estimates (water, Slop Index) as science.
- Leaking prompt or code content anywhere (screen, PNG, logs, test fixtures).
- Slides that look like one template with different numbers dropped in. A plain, default-looking slide counts as unfinished.

## 4. Product

### Command surface

```
slopdown                 # run the slides (default)
slopdown export          # write the share card as PNG (all three sizes, or --format instagram|linkedin|x)
slopdown doctor          # show which log folders were found and how many sessions parsed
slopdown debug           # developer diagnostics (counts per agent, slide data readiness). Only exists in debug builds, see 4.6
```

Flags (on root, persistent):

- `--year <yyyy>`: defaults to the current year.
- `--agent claude|codex|all`: default `all`.
- `--lang en|id`: default `en`. **[CALL]** English default because the name and the target audience are English. Indonesian is a later addition.
- `--water-per-prompt <mL>`: override the water constant (see 4.3).
- `--demo`: run on built-in sample data (for README GIFs and first-run experience).

### 4.1 Slides

**Writing rule:** every slide label is plain English that says exactly what the number is. The joke lives in the one-line commentary under the number, never in the label itself. A first-time user must understand each slide without knowing what "slop" means.

**Visual rule (the main appeal):** styling is what makes people share this, so each slide is designed, not just printed. Every slide has its own visual identity (its own palette, layout, and motion) drawn from what the slide is about. The heatmap looks like a real contribution graph, the water slide fills up like a glass, and so on. A viewer should want to screenshot any slide. The writing rule above still holds: creativity goes into color, layout, ASCII art, animation, and the commentary line, never into unclear label wording.

Constraints

- Truecolor first, with graceful fallback to 256 and 16 colors. Respect `NO_COLOR`.
- Must look right at 80x24 and adapt when the terminal is resized. **[CALL]** The footer takes two rows: the progress dots centered on the screen, the key hint two columns from the right edge, and one empty row below so nothing sits on the terminal edge. The smallest terminal is therefore 64x21.
- Animations are short, skippable with any key, and can be turned off with `--no-animation`. **[CALL]** Flag name chosen by the assistant.
- The PNG share card uses the same visual language as the finale.

Visual identity sketches:

| #   | Slide                         | Visual identity idea                                                              |
| --- | ----------------------------- | --------------------------------------------------------------------------------- |
| 1   | Hours spent with AI           | Big block-digit counter that counts up, clock or hourglass motif                  |
| 2   | Your activity this year       | Contribution-graph grid that fills in cell by cell, green shades                  |
| 3   | Your favorite model           | Three-place podium (2-1-3) with the agent icon above each model, share-of-usage bar for the winner |
| 4   | Your most vibed programming language | Pixel logos of the top three languages: the winner big with a share-of-edits bar and the whole slide tinted in its color, the runners-up below with their own logo and color |
| 5   | Estimated water wasted        | Blue palette, a glass that fills up as the number appears                         |
| 6   | Your most-used words          | Dark plum poster: the top word in giant pixel letters with a drop shadow and a tilted count stamp, #2 and #3 smaller |
| 7   | Late-night coding sessions    | Dark night sky with moon and stars, a 24-hour strip with the busiest hour glowing |
| 8   | Other stats                   | Dark thermal receipt that prints line by line, four line items and a total        |
| 9   | Your Slop Index               | Most dramatic slide: a half-circle gauge that fills to the score, then the title decodes out of noise |

Slides appear in this order. **The Slop Index is always the last slide (the finale).**

**Closing slide.** After the Slop Index there is a closing slide (not one of the nine recap slides, not on the share card): the Matrix look of the welcome slide (green on black, the rain thins out, a short sign-off log), "STAY TUNED FOR SLOPDOWN" decoding out of noise and next year's number rolling over like an odometer, then three share keys, shown as terminal prompt lines, for a card in the shape of each platform: `1`/`i` Instagram Story 1080x1920, `2`/`l` LinkedIn 1200x627, `3`/`x` X 1600x900. The file is saved in the current folder and the status line shows its name. **[CALL]** The Slop Index is still the last of the nine data slides; this slide is an epilogue, like the welcome is a prologue. The keys call `card.Save` and the same cards come from `slopdown export [--format instagram|linkedin|x|all]` (default `all`, also works with `--demo`). PNG library decided by the owner: `fogleman/gg`, with JetBrains Mono embedded in the binary.

**Welcome slide.** Before slide 1 there is a Matrix-style boot screen (not one of the nine recap slides, and not on the share card, green on black): digital rain, a short typed boot log, then the SLOPDOWN wordmark decoding out of noise, the slogan "Your vibe coding year, unwrapped.", a two-line explanation, the year, and a checklist of the agents that were looked for. Per agent it shows a check and the prompt count for the year, or a cross and "not found" when no prompts exist. Each agent has a small character-art icon (the Claude Code mascot and a terminal-prompt box for Codex), our own approximations and not official logos. The README disclaimer must cover them. Only counts are shown. **[CALL]** "Detected" means prompts found in the selected year, not just a log folder. With `--demo` it says demo data. **[CALL]** Owner request, 2026-12-13: a dim credit line "Vibed by Zikabyte" is the last row of the screen, shown once the explanation is on screen (and not on the share card).

| #   | On-screen label                      | Shown as                                                       | Data needed                                     | MVP |
| --- | ------------------------------------ | -------------------------------------------------------------- | ----------------------------------------------- | --- |
| 1   | **Hours spent with AI this year**    | total hours, e.g. `~412 h`                                     | session durations (see 4.4)                     | yes |
| 2   | **Your activity this year**          | GitHub-style heatmap, one cell per day, shaded by prompt count | timestamps                                      | yes |
| 3   | **Your favorite model this year**    | model name, plus how much of your usage it had                 | model name per assistant message                | yes |
| 4   | **Your most vibed programming language** | language name and share of edits                               | file extensions in the agent's edit/write calls | yes |
| 5   | **Estimated water wasted this year** | one number with a tilde, e.g. `~5 L`                           | prompt count (see 4.3)                          | yes |
| 6   | **Your most-used words in prompts**  | the top 3 words, each with its count                           | user text, stopword-filtered (see 10)           | yes |
| 7   | **Late-night coding sessions**       | sessions after midnight, busiest hour                          | timestamps                                      | yes |
| 8   | **Other stats from your year**       | four lines, see 4.5                                            | mixed                                           | yes |
| 9   | **Your Slop Index** (finale)         | score 0-100 plus a title                                       | composite of the signals above                  | yes |

Order is a **[CALL]**: open with the big, easy numbers (1-2), then the model and language, then the funny ones, then the misc slide, then the finale.

The share card (PNG) is made from the finale: it shows the Slop Index and title, plus headline numbers (ex: hours spent with AI, favorite model, estimated water) from slide 1, 2, 3, 4, 5, 6, and 8. It is an export, not a slide.

**Share card design (milestone 5).** **[CALL]** Package `internal/card`. The card is a terminal window, because that is the identity of slopdown: green on black like the welcome slide, a title bar with three dots and `slopdown — ~/<year>`, a prompt line (`$ slopdown --year 2026`, or `--demo`), thin scanlines, and a flat semi-black background behind the window (no rain or other random text there). The SLOPDOWN wordmark is the welcome slide's: the same block letters (shared through `internal/blockfont`, one cell is `u` wide and `2u` tall like a character) with the green gradient and the dark shadow. Under them comes the finale's pixel gauge (the same ring and colors, green to hot pink) with the score in block digits, then the title in extra bold, in the score's color, without brackets and without a shadow (only the SLOPDOWN wordmark has one), with its description. The wordmark and the slogan are centered; the prompt line stays on the left like a real prompt. Seven boxes with the label cut into the top border follow, one per slide and each with the accent of its slide and a small pixel picture (our own simple drawings, covered by the README disclaimer): an hourglass for the hours, the Claude Code mascot or the Codex terminal box (picked by `stats.ModelFamily`, a box with a question mark for other makers) for the model, the contribution graph for the active days, a glass that fills with the water estimate (one glass is 250 mL), a chat bubble for the words, and a sad face, a heart and a capital A for the three counters: hours with AI, favorite model (`stats.ModelTitle`), active days with a mini contribution graph and the streak, estimated water, the three most-used words, and the receipt counters (AI apologies, thank-yous, ALL CAPS). **[CALL]** Owner request, 2026-12-13: the last row holds the top language (only the winner) to the left of the receipt counters, as a tile in the language's own color with its logo from `internal/logos`, the name and the share of edits (36% of the row on the tall card, 42% on the wide ones so the name fits). Both layouts end with an install hint: the repo URL `github.com/Zikabyte/slopdown` (one constant, `repoURL`) typed after a prompt with a block cursor. The tall card adds a grey comment line above it (`# want your own recap? install slopdown at`) and says "demo data" on the same line when the numbers are samples. Only counts, model names, the top language and the top three words appear, never prompt text. Two layouts cover the three sizes: tall (Instagram Story 1080x1920, everything in one column, the window kept clear of the story's top and bottom bars as far as possible) and wide (LinkedIn 1200x627 and X 1600x900, gauge column on the left and boxes on the right) drawn on a 1200x627 canvas and scaled. All text is JetBrains Mono (regular, bold and extra bold), embedded in the binary, so the card looks the same on every machine and needs no font installed. All light text is flat white (`#FFFFFF`), with no tint; captions are flat grey. Text that is too long shrinks and then ends in an ellipsis. Files are named `slopdown-<year>-<instagram|linkedin|x>.png` and overwrite an earlier card with the same name; `--format instagram` keeps its name for the story size. Tests check sizes, the gauge fill against the score, odd data, and a coarse hash of the demo cards (16x16 block averages, low bits dropped) so that anti-aliasing differences between machines do not break it; regenerate with `go test ./internal/card -update`.

### 4.2 Slop Index

The finale and climax of the slideshow (the last slide). A parody score from 0 to 100 (higher means more slop), labeled as parody in the README, not in the finale itself (see below). It is built only from signals already computed for other slides, so it needs nothing extra from the logs.

**Formula (weights decided by the owner):**

`score = round(30*I + 30*C + 30*P + 10*L)`

Each component is its raw value divided by its "full" value, clamped to the range 0 to 1.

| Component        | What it measures                                                                             | Weight | Counts as 1.0 at **[CALL]** |
| ---------------- | -------------------------------------------------------------------------------------------- | ------ | --------------------------- |
| I, Intensity     | average hours spent with AI per active day                                                   | 30     | 4 hours or more             |
| C, Consistency   | active days divided by days since your first prompt of the year (to the end of the year, or today for the current year) | 30     | 35% of days or more         |
| P, Short prompts | share of your prompts shorter than 4 words                                                   | 30     | 20% or more                 |
| L, Late night    | share of sessions that start between 00:00 and 04:59 local time                              | 10     | 20% or more                 |

Notes:

- An active day is a day with at least one prompt from you.
- The "full" values are first guesses. Tune them against real logs at milestone 3. Weights and thresholds live in one config struct.
- The finale shows the score, the title, and two or three of the strongest components in plain words (for example "Late-night sessions: 22%"), so the number is never a mystery. The score is a joke and is never presented as science. **[CALL]** The owner decided on 2026-12-13 that the finale does not print a "parody, not science" line: everyone knows it is unserious. The water slide keeps its "rough estimate, not science" note.
- The AI's apology count stays on the misc slide and is not part of the score.
- **[CALL]** Only sessions with at least one prompt count toward the Late night share. A session starts at its first event. The title bands are [from, next from): 0-19, 20-39, 40-59, 60-79, 80-100, because the table above overlaps at the edges.
- **[CALL]** Decided by the owner on 2026-12-13: Consistency counts from the first prompt of the year, not from 1 January, so a late starter (or logs that only begin mid-year) is not scored as inconsistent for months with no data. `stats.PeriodDays(Result, now)` does the counting.
- Weights and thresholds live in `stats.SlopConfig` (`DefaultSlopConfig`). The table above holds the tuned values. The first guesses (6 h, 60%, 40%, 30%) were too high: a heavy user scored as a light one (26, "Side-Prompter"), so they were lowered on 2026-12-13.

**Titles.** Neutral on purpose, with no shared theme. Each has a one-line description shown under it. Chosen by the owner.

| Score  | Title                 | Description                                                                                     |
| ------ | --------------------- | ----------------------------------------------------------------------------------------------- |
| 0-20   | `Stack Overflow User` | You learned the hard way, you are going to take AI's job.                                       |
| 20-40  | `Side-Prompter`       | The AI is on the side. You are still the main character.                                        |
| 40-60  | `Average Vibe Coder`  | You and the AI build things together, mostly by feel.                                           |
| 60-80  | `Vibeaholic`          | You open the AI before you open the file. Just one more "make no mistakes" should do the trick. |
| 80-100 | `Slop King`           | You haven't typed a for loop in years. Your kingdom runs on tokens and a dream.                 |

### 4.3 Estimated water wasted

- Shown as **one number with a tilde** (e.g. `~5 L`), labeled "Estimated water wasted this year", with a small note under it: "rough estimate, not science".
- Formula: `prompt count x water per prompt`. Default water per prompt: **5 mL**. **[CALL]** Changed by the owner on 2026-12-13: the earlier default of 0.26 mL is Google's published figure for a median Gemini chat prompt, which is far too low for a coding-agent prompt (one prompt triggers many model calls). Nobody publishes a figure for agents; people quote roughly 1 to 5 mL for a short exchange and tens of mL for heavy multi-file tasks, so 5 mL is a round, deliberately rough number. Caveats (the README stays short on purpose, owner decision 2026-12-13, so they live here and in the water slide's own note): it is a guess, not a vendor figure; the 0.26 mL figure covers data-center cooling only and critics say it omits indirect water from electricity; an earlier academic estimate was about 50 mL per prompt.
- Agent coding sessions are heavier than a median text prompt, so the number is crude by nature. Make the constant overridable with `--water-per-prompt <mL>` so users can plug in their own estimate.
- Convert large values to friendly units (glass, bottle, jerrycan, kiddie pool) as a secondary line. Unit table lives in code, easy to extend.
- **[CALL]** Unit sizes in `internal/water`: glass 250 mL, bottle 500 mL, jerrycan 20 L, kiddie pool 300 L. `--water-per-prompt` must be above 0.
- What counts as "a prompt": user messages (low count, simple)
- **[OPEN]** Re-check the figures before launch; sources may update.

### 4.4 Definitions for the new slides

- **Hours spent with AI:** sum of the time between consecutive events inside a session, with each gap **capped at 10 minutes** so a session left open overnight does not inflate the total. Shown as hours, with a friendly comparison underneath (e.g. "about N movies").
- **Activity heatmap:** one cell per calendar day of the selected year, in the user's local time zone, shaded by number of prompts. Renders as colored blocks with Lip Gloss; seven rows (weekdays) by about 53 columns (weeks). Must still be readable in a narrow terminal. **[CALL]** No month fallback is needed: with one-column cells the grid is about 58 columns wide, and the minimum terminal width is 64. Cells are two columns wide when the terminal has room.
- **Top programming language:** map the file extension of every file the agent edited or wrote to a language name (`.go` -> Go, `.py` -> Python, ...). Only the language name and percentage are shown. File names and paths are never shown. Extension map lives in one file and is easy to extend. Needs verification against the real log format. **[CALL]** The slide shows the top three languages (owner request, 2026-12-13): the winner large as before, then the second and third side by side with their own logo, name, share and bar, each in its own color. A terminal too short for them (under 22 rows) shows the winner alone, and so does a year with one language. `stats.Result` carries `TopLanguages` (up to three, with shares) while `TopLanguage` stays the winner. Each logo is a logo of the language, drawn by us as a 14x14 pixel picture in half-block characters (our own simplified drawings, not official artwork; the README disclaimer must cover them). Languages without a drawing get a tile in the language color with a two-letter code, so every language has a picture. Colors and logos live in `internal/logos` (`colors.go`, `logos.go`, `pixfont.go`), shared by the slideshow and the share card.
- **Most-used words in prompts:** the top three, each a single word (owner decision, 2026-12-13; it was one word before). Lowercase, letters only, at least 3 characters, stopwords removed (English and Indonesian lists), no words that look like identifiers or secrets. Computed in memory; only the top three words and their counts leave the aggregation step.
- Top language, decided by the owner: only programming languages count (code plus HTML/CSS). Markdown, TXT, JSON, YAML and SVG are ignored. The parser keeps the lowercase extension only, never the path. Claude Code: `Edit`, `Write`, `MultiEdit`, `NotebookEdit` calls. Codex: the `*** Add File:` and `*** Update File:` headers of the patch passed to the `exec` tool.
- **[CALL]** Hours: every event of a session counts, tool calls too, and timestamps are sorted per session before gaps are measured. Sessions of two agents running at the same time add up.
- **[CALL]** Most-used words: a whitespace-separated chunk is dropped as a whole when anything but letters is left after trimming punctuation at its edges (digits, `_`, `/`, `.`, quotes), or when it has mixed capitals (camelCase). Fenced code, inline code and links are removed first. The count is the number of occurrences, so one long pasted prompt can weigh a lot.

### 4.5 Slide 8: Other stats from your year

One slide, four plain lines, each with a short joke underneath:

1. **Times the AI apologized**: assistant messages matching an apology list ("sorry", "apologize", "my mistake", ...).
2. **Times you said thank you**: user messages matching a thanks list. include Indonesian ("makasih", "terima kasih") as well as English.
3. **Times you typed in ALL CAPS**: user messages that are mostly uppercase letters. Definition at least 8 letters and at least 70% uppercase. Code blocks and pasted logs are ignored.
4. **Your longest streak**: most consecutive calendar days (local time) with at least one session, shown as "N days".

**[CALL]** The streak counts days with at least one prompt (the same as an active day), not any session. ALL CAPS ignores messages of 40 or more lines. A prompt with no words (a pasted screenshot) counts as a short prompt.

All text matchers live in one file (`internal/stats/matchers.go`) as plain lists so they are easy to edit and test.

**[CALL]** The slide looks like a till receipt with the four items and a TOTAL. The total adds up apologies, thank-yous and ALL CAPS prompts; the streak is in days and is not part of it. `stats.Result` also carries `TopModels` (the three most-used models with their shares) for the podium on slide 3, while `FavoriteModel` stays the winner. In the debug build `debug render --slide N` counts the welcome slide as slide 1, so the Slop Index is `--slide 10`.

### 4.6 `slopdown debug` (developer only)

Diagnostics for the owner while building. It is compiled **only** with the `debug` build tag, so normal builds, `go install`, and releases do not contain it, and `slopdown --help` never lists it. `doctor` is for users ("were my logs found?"). `debug` is for the developer ("what exactly did the parser see?").

Output, all counts, dates, names and folder paths, never message text:

- For each agent (Claude Code, Codex): found or not, log folder path, number of log files (Codex: also how many are `.zst`), total size, first and last event date, sessions, prompts, assistant messages, models seen with their message counts, and how many lines were skipped because they failed to parse.
- Total prompts across all agents, with the per-agent split.
- Slide readiness: for each slide, whether the data it needs was found (timestamps, model names, file-edit calls for the top language, and so on). This answers the open question of whether the real logs contain what the slides need.
- Time taken to discover and parse.
- Respects `--agent` and `--year`.
- `--file <path>` parses one log file (needs `--agent claude` or `codex`). `--show-top-words` also prints the most-used words; without it only their counts are shown.
- `debug render --slide N [--t 0..1] [--width W --height H] [--plain]` prints one slide frame of the demo data. `debug logos [--lang Go] [--plain] [--keys]` shows every language logo (all languages of the extension map) for auditing.

A "prompt" is a message you typed, not a tool result or a system message.

How it is built:

- `cmd/debug.go` starts with the line `//go:build debug`, followed by a blank line, and registers itself in `init()`.
- Run it with `go run -tags debug . debug`, or build with `go build -tags debug -o slopdown-debug.exe .`.
- Release builds (GoReleaser, `go install`) never pass the tag. Do not add it to the release config.
- A file excluded by a build tag is not compiled, so a plain `go build ./...` cannot catch mistakes in it. Always run build, vet and tests **both** with and without `-tags debug`.
- The privacy rules in section 10 apply in full. Folder paths can contain the user's name, so do not paste debug output into public issues without checking it first.

## 5. Data sources (local logs)

All paths are relative to the user's home folder (`%USERPROFILE%` on Windows). **Verify on the real machine; formats change between versions. Do not assume field names: inspect real files first.**

| Agent       | Location                                                                                                                                          | Format            | Confidence                       |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | -------------------------------- |
| Claude Code | `~/.claude/projects/<project>/<session>.jsonl` (plus nested subagent files)                                                                       | JSONL             | high                             |
| Codex       | `~/.codex/sessions/*.jsonl`, `archived_sessions/`; older rollouts may be `.jsonl.zst`                                                             | JSONL, zstd       | high                             |
| Antigravity | `~/.gemini/antigravity/` and `~/.gemini/antigravity-ide/`; `brain/<id>/.system_generated/logs/transcript.jsonl`; `conversations/*.pb` is protobuf | JSONL (+protobuf) | low, **experimental, after MVP** |

Notes:

- Log lines can be very long. Increase the `bufio.Scanner` buffer (or use `bufio.Reader`).
- Antigravity layout moved between versions, and some installs have empty `brain/` folders. The parser must tolerate missing data. Skip protobuf for now.
- `slopdown doctor` exists mostly to make these differences visible.
- Claude Code: an assistant message is split over several lines (one per content block) that share `message.id`. IDE extensions wrap prompts in context blocks (`<ide_opened_file>`, `<system-reminder>`, ...), which the parser strips (`internal/parser/clean.go`). Subagent transcripts have `isSidechain: true` and are dropped.
- Codex: the model is announced by `turn_context` records, not on messages. Prompts are `response_item` messages with role `user`. Sessions started by another agent have `source.subagent` and are skipped.

## 6. Architecture

```
slopdown/
├── main.go                  # calls cmd.Execute() only
├── cmd/
│   ├── root.go              # default command: runs the slides
│   ├── export.go            # PNG card
│   ├── doctor.go
│   └── debug.go             # //go:build debug (never in release builds)
└── internal/
    ├── discover/            # find log files per agent
    ├── parser/              # stream JSONL -> normalized Events (one file per agent)
    ├── stats/               # Events -> Stats (counters only)
    ├── water/               # constants, estimate, unit conversion
    ├── ui/                  # Bubble Tea model, Lip Gloss styles, slides
    ├── blockfont/           # block letters and digits shared by ui and card
    ├── logos/               # language logos and colors shared by ui and card
    └── card/                # PNG rendering
```

Data flow: `discover` -> `parser` (stream, one goroutine per file, bounded) -> normalized `Event` -> `stats` (aggregate into counters) -> `ui` / `card`.

Normalized `Event`: agent, session id, timestamp, model, role (user/assistant), and the message text **held in memory only**. The text is used to update counters and then discarded.

Rules:

- `internal/` packages never import `cmd`. No import cycles.
- `stats` is pure (no I/O) so it can be table-tested.

## 7. Stack

- Go (latest stable from go.dev/dl). Developed on **Windows + VS Code**; must also build on macOS and Linux.
- CLI: `github.com/spf13/cobra`.
- TUI: Bubble Tea **v2** (`charm.land/bubbletea/v2`) and Lip Gloss **v2** (`charm.land/lipgloss/v2`). Many tutorials online use v1; follow the v2 docs and upgrade guide.
- zstd: `github.com/klauspost/compress/zstd`.
- PNG: `fogleman/gg` with JetBrains Mono embedded through `go:embed` (SIL Open Font License, the license text sits next to the fonts in `internal/card/fonts/`), decided by the owner on 2026-12-13. The font comes inside the binary, so installing slopdown needs nothing else. Added in milestone 5.
- Release: GoReleaser (Windows/macOS/Linux binaries for amd64 and arm64, Homebrew tap, Scoop bucket, winget, Linux packages, `go install`). `.goreleaser.yaml` has no build tags, so the `debug` command is never in a release. `.github/workflows/release.yml` runs it when a `v*` tag is pushed. The Homebrew cask goes to `Zikabyte/homebrew-tap`, the Scoop manifest to `Zikabyte/scoop-bucket` and the winget manifest is a pull request from the fork `Zikabyte/winget-pkgs` to `microsoft/winget-pkgs`, each only when its secret (`HOMEBREW_TAP_TOKEN`, `SCOOP_BUCKET_TOKEN`, `WINGET_TOKEN`) exists, so a release works before those repositories do. The `.deb`, `.rpm`, `.apk` and Arch packages are built by `nfpms` and need nothing extra; their maintainer is a GitHub noreply address **[CALL]** so no personal email is published. The version comes from `-ldflags` (`cmd.version`), or from the module version for `go install`, or is `dev`. Check locally with `goreleaser check` and `goreleaser release --snapshot --clean --skip=publish`.
- Demo GIF: VHS (Charm).

## 8. Conventions and commands

- Format: `gofmt` (the VS Code Go extension does it on save). Lint: `go vet ./...`.
- Tests: `go test ./...`. Use table-driven tests. **Fixtures are synthetic only; never commit real logs.**
- Errors: return and wrap with `%w`; no panics for expected failures. User-facing errors are short and funny-but-clear.
- No global mutable state. Pass dependencies explicitly.
- Comments in English, explaining _why_, not _what_.
- Common commands: `go run .`, `go run . --demo`, `go build ./...`, `go test ./...`, `go mod tidy`.
- Debug build: `go run -tags debug . debug`, `go build -tags debug ./...`, `go vet -tags debug ./...`. Run checks both with and without the tag (see 4.6).

## 9. Milestones

1. Read one Claude Code JSONL file and print message count and favorite model.
2. Walk the whole log folder as a Cobra command. Add `slopdown debug` here (debug build only); it is how we check that the parser sees the real logs.
3. Add stats: hours spent, heatmap data, top language, most-used words, late-night sessions, estimated water, and the misc stats (apologies, thank-yous, ALL CAPS, longest streak).
4. Bubble Tea slideshow with Lip Gloss styles, driven by `--demo` data first. Styling is the point of this milestone: one slide at a time, each with its own look (see 4.1, Visual rule).
5. PNG share card.
6. GoReleaser, README, demo GIF, launch.

## 10. Privacy and safety (hard rules)

- Everything runs locally. **No network calls**, ever, unless the owner explicitly decides otherwise.
- Never print, store, or render prompt or response text. Only aggregate numbers (and model names) reach the screen or the card.
- No prompt excerpts in error messages or debug output. `slopdown debug` prints counts, dates, model names and folder paths only.
- The only text-derived strings allowed on screen are the three most-used words (see 4.4). Everything else text-based is a count.
- Do not modify or delete anything under the agents' log folders. Read-only.
- Real logs never go in the repo, tests, issues, or screenshots.

## 11. Launch notes

- Keep the GitHub repo **private** until the README and GIF are ready; launch in one go (star velocity matters more than a slow trickle).
- License: MIT, in `LICENSE`, copyright holder "Zikabyte" **[CALL]** (the public handle, not a legal name; change it if you want a different holder).
- README must say plainly: parody, estimates are rough, not affiliated with any AI vendor or music service.
- Do not put AI vendor names in the project or command name.
- `README.md` is the front page and stays short and confident (owner decision, 2026-12-13): badges, the demo GIF (`docs/demo.gif`, recorded with `vhs docs/demo.tape`, which needs `slopdown` on the PATH plus VHS, ttyd and ffmpeg), install, four commands, the title as the SLOPDOWN wordmark on a transparent background (`docs/logo.svg`, written by `go run docs/gen_logo.go` from the same block font as the welcome slide), the demo share card (`docs/card.png`, from `slopdown export --demo`), two lines on privacy, and one short disclaimer (parody, rough numbers, no vendor affiliation, own pixel drawings). It does not explain the slides or the Slop Index formula; that is the surprise.
- Launch plan: a Show HN and Reddit post on the same day, v0.1 release, submit to awesome lists.

## 12. Open questions for the owner

- [ ] Final name (`slopdown`) and availability check.
- [ ] Verify against real logs that everything the new slides need exists (tool-call file extensions for top language, timestamps for sessions). Drop any slide whose data is missing.
- [x] PNG library: `fogleman/gg` with embedded JetBrains Mono (owner, 2026-12-13).
- [ ] Do we want a plugin interface for community-contributed parsers? (Good for contributors, adds scope.)
