<div align="center">

# slopdown

**Your vibe coding year, unwrapped.**

A terminal slideshow that reads your local AI coding-agent logs and roasts your year with them,
plus a share card you can post.

[![CI](https://github.com/Zikabyte/slopdown/actions/workflows/ci.yml/badge.svg)](https://github.com/Zikabyte/slopdown/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Zikabyte/slopdown?sort=semver)](https://github.com/Zikabyte/slopdown/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/Zikabyte/slopdown)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

<img src="docs/demo.gif" alt="slopdown running in a terminal: a Matrix-style intro, then one slide after another ending with the Slop Index" width="800">

</div>

---

`slopdown` is a fun, offline, single-binary CLI. It finds the logs your coding agents already keep on your
machine, counts a few harmless things (hours, days, models, languages, "please"s), and plays them back as a
series of full-screen terminal slides. The last slide is your **Slop Index**, a score from 0 to 100 with a title
like `Average Vibe Coder` or `Slop King`.

It is a parody. It is **not** a usage tracker, a cost tool, or a code-quality linter, and the joke is always on
you, never on people who use AI.

```text
$ slopdown --demo
```

<p align="center">
  <img src="docs/card.png" alt="The slopdown share card: a terminal window with the Slop Index gauge and six stat boxes" width="760">
</p>

## Install

```sh
go install github.com/zikabyte/slopdown@latest
```

Or grab a binary for Windows, macOS or Linux from the
[releases page](https://github.com/Zikabyte/slopdown/releases) (an archive per platform, with a `checksums.txt`).

```sh
brew install zikabyte/tap/slopdown
```

It is one static binary. The font for the share card is embedded, so nothing else needs to be installed.

## Try it

```sh
slopdown --demo     # built-in sample data, no logs needed
slopdown            # your own year
slopdown doctor     # which log folders were found, and how many sessions could be read
slopdown export     # save the share card as PNG files in the current folder
```

Move with `→` / `space` / `enter` and `←`, jump with `g` and `G`, quit with `q`. The first press during an
animation just finishes it.
After the Slop Index there is a closing slide where `1`, `2` and `3` save the share card (Instagram Story,
LinkedIn, X).

## The slides

Every slide has its own look (its own colors, layout and motion). The label always says plainly what the number
is, and the joke lives in the line under it.

| #   | Slide                                | What it shows                                                                     |
| --- | ------------------------------------ | --------------------------------------------------------------------------------- |
| –   | Welcome                              | Matrix-style boot screen and a checklist of the agents that were found            |
| 1   | Hours spent with AI this year        | A block-digit counter and how many movies that is                                 |
| 2   | Your activity this year              | A GitHub-style contribution graph, one cell per day                               |
| 3   | Your favorite model this year        | A podium of your three most-used models                                           |
| 4   | Your most vibed programming languages| Logos of your top three languages and their share of your file edits              |
| 5   | Estimated water wasted this year     | A glass that fills up (a rough estimate, see [Water](#about-the-water-number))    |
| 6   | Your most-used words in prompts      | Your top three words, as a poster                                                 |
| 7   | Late-night coding sessions           | Sessions after midnight and your busiest hour, under a night sky                  |
| 8   | Other stats from your year           | A receipt: AI apologies, your thank-yous, ALL CAPS prompts, longest streak        |
| 9   | Your Slop Index                      | A gauge that fills to your score, then your title decodes out of noise            |
| –   | Closing                              | Save the share card for the platform you want                                     |

## The Slop Index

A parody score. It only uses numbers the other slides already show.

`score = round(30·I + 30·C + 30·P + 10·L)`, where each part is its value divided by its "full" value, capped at 1.

| Part | What it measures                                                         | Counts as 1.0 at   |
| ---- | ------------------------------------------------------------------------ | ------------------ |
| I    | Average hours with AI per active day                                     | 4 hours or more    |
| C    | Active days, out of the days since your first prompt of the year         | 35% of days        |
| P    | Share of your prompts shorter than 4 words                               | 20% of prompts     |
| L    | Share of sessions that start between 00:00 and 04:59                     | 20% of sessions    |

| Score  | Title                 |
| ------ | --------------------- |
| 0-19   | `Stack Overflow User` |
| 20-39  | `Side-Prompter`       |
| 40-59  | `Average Vibe Coder`  |
| 60-79  | `Vibeaholic`          |
| 80-100 | `Slop King`           |

The weights and thresholds are first guesses tuned on a handful of logs. They are a joke, not a measurement.

## What it reads

| Agent       | Where                                                   |
| ----------- | ------------------------------------------------------- |
| Claude Code | `~/.claude/projects/**/*.jsonl`                         |
| Codex       | `~/.codex/sessions` and `~/.codex/archived_sessions` (`.jsonl`, and `.zst` for older rollouts) |

On Windows `~` is `%USERPROFILE%`. Use `--agent claude` or `--agent codex` to look at just one. The log formats
are not documented by the agents and can change between versions, which is what `slopdown doctor` is for.

Quick definitions, so the numbers are not a mystery:

- **A prompt** is a message you typed. Tool results, system messages and sub-agent traffic are not prompts.
- **Hours** add up the time between consecutive events in a session, each gap capped at 10 minutes, so a session
  left open overnight does not count as a night of work.
- **An active day** is a day with at least one prompt, in your local time zone.
- **Top language** comes from the file extensions of the files the agent edited or wrote. Only programming
  languages count (code, plus HTML and CSS).
- **Most-used words** are the three most frequent lowercase words of three letters or more, after English and
  Indonesian stopwords, code blocks, links and anything that looks like an identifier are removed.

## Privacy

This is the part that matters most for a tool that reads your logs.

- **Everything runs on your machine.** slopdown makes no network calls, ever. There is no server, no account and
  no telemetry.
- **It never shows or stores what you typed or what the AI answered.** Messages are read in memory, turned into
  counters, and dropped. Only numbers, model names, language names and your top three words reach the screen or
  the share card.
- **It only reads.** It never modifies or deletes anything in your agents' log folders.
- File names and paths are never shown. Only the extension is kept, to work out the language.
- The share card holds your numbers, so `slopdown export` writes it to your current folder and nowhere else.
  Look at it before you post it.

## About the water number

The "estimated water wasted" slide is `prompts × water per prompt`, with a default of **5 mL per prompt**. Please
read it as a joke with a unit, not as science:

- Nobody publishes a figure for coding agents. One prompt to an agent triggers many model calls, so it is far
  heavier than a single chat message. 5 mL is a deliberately round, rough guess.
- Google has published about 0.26 mL for a median Gemini text prompt. That covers data-center cooling only, and
  critics say it leaves out the water used to generate the electricity. An earlier academic estimate was around
  50 mL per prompt.
- Use your own number with `--water-per-prompt <mL>` (it must be above 0).

## Share cards

`slopdown export` writes a PNG that looks like a terminal window, with your Slop Index and the headline numbers.
It never contains anything you typed.

| Flag value  | File                              | Size       |
| ----------- | --------------------------------- | ---------- |
| `instagram` | `slopdown-<year>-instagram.png`   | 1080×1920 (Story) |
| `linkedin`  | `slopdown-<year>-linkedin.png`    | 1200×627   |
| `x`         | `slopdown-<year>-x.png`           | 1600×900   |

`--format all` is the default. `--demo` works here too, and the card then says "demo data".

## Flags

| Flag                      | Meaning                                                              |
| ------------------------- | -------------------------------------------------------------------- |
| `--year <yyyy>`           | Which year to look at (default: the current year)                    |
| `--agent claude\|codex\|all` | Which agent's logs to read (default: `all`)                       |
| `--demo`                  | Use built-in sample data instead of your logs                        |
| `--no-animation`          | Skip the entrance animations and show every slide finished           |
| `--water-per-prompt <mL>` | Water counted per prompt (default: 5)                                |
| `-v`, `--version`         | Print the version                                                    |

Your terminal should be at least 64×21; 80×24 is comfortable. Truecolor looks best, and it falls back to 256 and
16 colors. `NO_COLOR` is respected.

## Build from source

```sh
git clone https://github.com/Zikabyte/slopdown
cd slopdown
go run . --demo
go test ./...
```

There is also a developer-only `debug` command (parser diagnostics and a slide previewer) that is compiled only
with the `debug` build tag, so it is never in a normal build or a release:

```sh
go run -tags debug . debug
```

Tests use synthetic fixtures only. Please never commit real agent logs, and never paste debug output into a
public issue without reading it first, because it contains folder paths.

## Disclaimer

slopdown is a parody for fun. The numbers are rough, the water figure is an estimate, and the Slop Index is not a
real measure of anything.

It is **not affiliated with, endorsed by or connected to** Anthropic, OpenAI, Google or any other AI vendor or
company. Product and company names belong to their owners and are used only to say which logs it can read.

The little mascot and terminal-prompt icons, and the programming-language logos, are our own simplified pixel
drawings made for this project. They are **not official logos or artwork** of anyone.

## Credits

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss), [Cobra](https://github.com/spf13/cobra),
[gg](https://github.com/fogleman/gg) and [klauspost/compress](https://github.com/klauspost/compress). The share
card uses [JetBrains Mono](https://www.jetbrains.com/lp/mono/) under the SIL Open Font License (the license text
is in `internal/card/fonts/`).

## License

[MIT](LICENSE) © Zikabyte
