# Go-Forge-Logos 🚀

[![Go Report Card](https://goreportcard.com/badge/github.com/MarwanMohsenAhmed/go-forge-logos)](https://goreportcard.com/report/github.com/MarwanMohsenAhmed/go-forge-logos)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0)

**Go-Forge-Logos** is a high-performance, standalone CLI for creating sexy ASCII fonts and animated logos in your terminal. Built entirely in Go, it focuses on extreme speed, zero dependencies, and premium visual effects.

Based on the original [cfonts](https://github.com/dominikwilkowski/cfonts) but redesigned for maximum Go-powered performance.

---

## ✨ Features
- **6 Premium Animation Styles**: `slide`, `glitch`, `neon`, `rainbow`, `pulse`, and `blink`.
- **13 Classic Fonts**: All the favorites from `cfonts` including `block`, `3d`, `tiny`, `huge`, and `slick`.
- **TrueColor Support**: 24-bit RGB gradients that shift smoothly across letters.
- **Robust Parsing**: Flags can be placed anywhere in the command.
- **Standalone Binary**: No runtime dependencies. Just the binary and your terminal.

---

## 🏗️ Standalone Installation

You can install `go-forge-logos` on any device with Go installed using a single command. You **do not** need to download this repository manually:

```bash
go install github.com/MarwanMohsenAhmed/go-forge-logos@latest
```

This will compile the project and place the `go-forge-logos` binary in your `$GOPATH/bin` folder.

---

## 🎨 Animation Showcase

Bring your console to life with the `--animate` (or `-n`) flag!

### Cyberpunk Neon
```bash
go-forge-logos "NEON CITY" --animate --style neon --speed 150
```

### High-Energy Glitch
```bash
go-forge-logos "SYSTEM ERROR" --animate --style glitch --speed 50
```

### Shimmering Slide (Gradient Flow)
```bash
go-forge-logos "SHIMMER" --animate --style slide --speed 50 --gradient cyan,magenta
```

---

## 🛠️ Usage

### Basic Text
```bash
go-forge-logos "Hello World" -c yellow
```

### Gradients and Alignment
```bash
go-forge-logos "Forge" --gradient red,blue --align center --font huge
```

### Pipe Support
```bash
echo "Piped Input" | go-forge-logos --colors green
```

---

## ⚙️ Options

| Flag | Shorthand | Description |
| :--- | :--- | :--- |
| `--font` | `-f` | Font style (block, slick, tiny, etc.) |
| `--colors` | `-c` | Comma-separated colors or hex codes |
| `--gradient` | `-g` | Two colors for a gradient |
| `--animate` | `-n` | Enable animation mode |
| `--style` | | Animation style: `rainbow`, `slide`, `pulse`, `neon`, `glitch`, `blink` |
| `--speed` | | Animation speed in ms (default: 100) |
| `--align` | `-a` | Alignment: `left`, `center`, `right` |
| `--letter-spacing` | `-s` | Space between characters |

---

## 🤝 Credits
This project is a high-performance Go implementation and expansion of the excellent [cfonts](https://github.com/dominikwilkowski/cfonts) library.

## 📄 License
GPL-3.0. See the [LICENSE](../go/LICENSE) file for details.
