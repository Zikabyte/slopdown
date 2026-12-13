<div align="center">

<img src="docs/logo.svg" alt="slopdown" width="420">

**Your vibe coding year, unwrapped.**

Turn your local AI coding-agent logs into a Spotify Wrapped-style terminal slideshow and a share card.

[![CI](https://github.com/Zikabyte/slopdown/actions/workflows/ci.yml/badge.svg)](https://github.com/Zikabyte/slopdown/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Zikabyte/slopdown?sort=semver)](https://github.com/Zikabyte/slopdown/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/Zikabyte/slopdown)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

<img src="docs/demo.gif" alt="slopdown running in a terminal" width="800">

</div>

## Install

Pick your platform. Manual installs use the binaries on the
[releases page](https://github.com/Zikabyte/slopdown/releases).

### Windows

[Windows Terminal](https://aka.ms/terminal) gives the best colors.

#### Package manager (Winget/Scoop)

Needs [winget](https://learn.microsoft.com/windows/package-manager/winget/) (included in current Windows) or
[Scoop](https://scoop.sh) installed.

```powershell
# winget
winget install Zikabyte.slopdown

# Scoop
scoop bucket add zikabyte https://github.com/Zikabyte/scoop-bucket
scoop install slopdown
```

#### Manual

Download `slopdown_<version>_windows_amd64.zip` (or `arm64`) and unzip it. Put `slopdown.exe` in a folder on your
`PATH`, or run it from where you unzipped it:

```powershell
.\slopdown.exe --demo
```

### macOS

#### Package manager (Homebrew)

Needs [Homebrew](https://brew.sh) installed.

```sh
brew install zikabyte/tap/slopdown
```

#### Manual

Download `slopdown_<version>_darwin_arm64.tar.gz` (Apple silicon) or `darwin_amd64` (Intel):

```sh
tar -xzf slopdown_*_darwin_*.tar.gz
sudo mv slopdown /usr/local/bin/
```

If macOS blocks a binary you downloaded in the browser, run `xattr -d com.apple.quarantine slopdown` once.

### Linux

#### Package manager

Download the package for your distribution (`amd64` or `arm64`) and install it:

```sh
sudo dpkg -i slopdown_*_linux_amd64.deb                     # Debian, Ubuntu
sudo rpm -i slopdown_*_linux_amd64.rpm                      # Fedora, RHEL, openSUSE
sudo apk add --allow-untrusted slopdown_*_linux_amd64.apk   # Alpine
sudo pacman -U slopdown_*_linux_amd64.pkg.tar.zst           # Arch
```

#### Manual

Download `slopdown_<version>_linux_amd64.tar.gz` (or `arm64`):

```sh
tar -xzf slopdown_*_linux_*.tar.gz
sudo mv slopdown /usr/local/bin/
```

### Go

Any platform, with Go 1.26 or newer.

#### go install

```sh
go install github.com/zikabyte/slopdown@latest
```

#### From source

```sh
git clone https://github.com/Zikabyte/slopdown
cd slopdown
go build -o slopdown .
```

## Use

```sh
slopdown --demo     # try it on sample data
slopdown            # your own year
slopdown export     # save the share card as PNG (Instagram Story, LinkedIn, X)
slopdown doctor     # check that your agent logs were found
```

It reads Claude Code and Codex logs. `--year` and `--agent claude|codex` narrow it down, and `slopdown --help`
lists the rest.

<p align="center">
  <img src="docs/card.png" alt="The slopdown share card" width="760">
</p>

## Private by design

Everything runs on your machine, with no network calls and no telemetry. Your prompts are counted, never shown
or stored: only numbers, model names, language names and your three most-used words reach the screen or the card.

## About

A parody, for fun. The numbers (the water estimate included) are rough, and slopdown is not affiliated with any
AI vendor. The mascot and language logos are our own pixel drawings, not official artwork.

<div align="center">

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss), [Cobra](https://github.com/spf13/cobra) and
[gg](https://github.com/fogleman/gg). The card uses [JetBrains Mono](https://www.jetbrains.com/lp/mono/) (SIL
OFL).

[MIT](LICENSE) © Zikabyte

</div>
