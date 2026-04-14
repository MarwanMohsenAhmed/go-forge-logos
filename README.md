# Go-Forge-Logos 🚀

```
 ███████╗ ██████╗  ██████╗  ██████╗ ██╗  ██╗ ██████╗  ██████╗ ██╗  ██╗
 ██╔════╝██╔═══██╗██╔═══██╗██╔═══██╗██║ ██╔╝██╔═══██╗██╔═══██╗██║ ██╔╝
 █████╗  ██║   ██║██║   ██║██║   ██║█████╔╝ ██║   ██║██║   ██║█████╔╝ 
 ██╔══╝  ██║   ██║██║   ██║██║   ██║██╔═██╗ ██║   ██║██║   ██║██╔═██╗ 
 ██║     ╚██████╔╝╚██████╔╝╚██████╔╝██║  ██╗╚██████╔╝╚██████╔╝██║  ██╗
 ╚═╝      ╚═════╝  ╚═════╝  ╚═════╝ ╚═╝  ╚═╝ ╚═════╝  ╚═════╝ ╚═╝  ╚═╝
```

[![Go Report Card](https://goreportcard.com/badge/github.com/MarwanMohsenAhmed/go-forge-logos)](https://goreportcard.com/report/github.com/MarwanMohsenAhmed/go-forge-logos)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0)
[![Go Version](https://img.shields.io/github/go-mod/go-version/MarwanMohsenAhmed/go-forge-logos)](https://go.dev/)

**High-performance CLI for creating sexy ASCII fonts and animated logos in your terminal.** Built entirely in Go with zero dependencies.

Based on the original [cfonts](https://github.com/dominikwilkowski/cfonts) but redesigned for maximum Go-powered performance.

---

## ✨ Features

- 🎬 **6 Premium Animations** - `slide`, `glitch`, `neon`, `rainbow`, `pulse`, `blink`
- 🔤 **13 Classic Fonts** - `block`, `3d`, `tiny`, `huge`, `slick`, and more
- 🌈 **TrueColor Gradients** - 24-bit RGB with smooth color transitions
- ⚡ **Blazing Fast** - Zero dependencies, standalone binary
- 🛠️ **Robust Parsing** - Flags anywhere: `go-forge-logos "Text" -f block` or `-f block "Text"`
- 📥 **Pipe Support** - `echo "Hello" | go-forge-logos -c green`
- 🖥️ **Cross-Platform** - Windows, macOS, Linux

---

## 📦 Installation

### From Source (Recommended)

```bash
go install github.com/MarwanMohsenAhmed/go-forge-logos@latest
```

### Build from Repository

```bash
git clone https://github.com/MarwanMohsenAhmed/go-forge-logos.git
cd go-forge-logos
go build -ldflags "-X main.Version=1.4.0" -o go-forge-logos
```

---

## 🚀 Quick Start

### Basic Text

```bash
go-forge-logos "Hello World" -c yellow
```

```
 H   H  EEEEE  L      L      OOO       W   W  OOO   RRRR   L      DDDD  
 H   H  E      L      L     O   O      W   W O   O  R   R  L      D   D 
 HHHHH  EEEE   L      L     O   O      W W W O   O  RRRR   L      D   D 
 H   H  E      L      L     O   O      W W W O   O  R R    L      D   D 
 H   H  EEEEE  LLLLL  LLLLL  OOO        W W   OOO   R  R   LLLLL  DDDD  
```

### Gradient + Alignment

```bash
go-forge-logos "FORGE" --gradient cyan,magenta --align center --font huge
```

### Multi-line Text

```bash
go-forge-logos "LINE ONE|LINE TWO" -f block -c cyan
```

---

## 🎬 Animation Showcase

Bring your console to life with the `--animate` (or `-n`) flag!

### 🌈 Rainbow Cycle

```bash
go-forge-logos "RAINBOW" --animate --style rainbow --speed 100
```

### 🌊 Gradient Slide

```bash
go-forge-logos "SLIDE" --animate --style slide --speed 50 --gradient cyan,magenta
```

### 💥 Glitch Effect

```bash
go-forge-logos "GLITCH" --animate --style glitch --speed 50
```

### 💡 Neon Sign

```bash
go-forge-logos "NEON" --animate --style neon --speed 150
```

### 💫 Pulse Effect

```bash
go-forge-logos "PULSE" --animate --style pulse --speed 100
```

### 👁️ Blink Effect

```bash
go-forge-logos "BLINK" --animate --style blink --speed 200
```

---

## ⚙️ Options

### Text Styling

| Flag | Shorthand | Default | Description |
|------|-----------|---------|-------------|
| `--font` | `-f` | `block` | Font style (see fonts below) |
| `--colors` | `-c` | `system` | Comma-separated colors or hex codes |
| `--gradient` | `-g` | - | Two colors for gradient |
| `--background` | `-b` | `transparent` | Background color |
| `--align` | `-a` | `left` | Alignment: `left`, `center`, `right` |

### Typography

| Flag | Shorthand | Default | Description |
|------|-----------|---------|-------------|
| `--letter-spacing` | `-s` | `1` | Space between characters (0-100) |
| `--line-height` | `-h` | `1` | Space between lines (1-50) |
| `--max-length` | `-m` | `0` | Max characters per line |
| `--spaceless` | - | `false` | No space between characters |

### Animation

| Flag | Shorthand | Default | Description |
|------|-----------|---------|-------------|
| `--animate` | `-n` | `false` | Enable animation mode |
| `--style` | - | `rainbow` | Animation style (see below) |
| `--speed` | - | `100` | Animation speed in ms |

### Advanced

| Flag | Shorthand | Default | Description |
|------|-----------|---------|-------------|
| `--raw` | `-r` | `false` | Raw ANSI output |
| `--version` | `-v` | - | Display version |
| `--independent` | `-i` | `false` | Independent gradient per line |
| `--transition` | `-t` | `false` | Transition gradient |

---

## 🔤 Available Fonts

```
┌─────────────┬──────────────┬─────────────┐
│   block     │    slick     │    tiny     │
├─────────────┼──────────────┼─────────────┤
│    grid     │   pallet     │    shade    │
├─────────────┼──────────────┼─────────────┤
│   chrome    │   simple     │ simpleblock │
├─────────────┼──────────────┼─────────────┤
│     3d      │    huge      │   console   │
└─────────────┴──────────────┴─────────────┘
```

Preview a font:
```bash
go-forge-logos "SAMPLE" -f tiny -c cyan
```

---

## 🎨 Color Options

### Named Colors

```
black, red, green, yellow, blue, magenta, cyan, white
gray, grey, blackbright, redbright, greenbright
yellowbright, bluebright, magentabright, cyanbright, whitebright
```

### Hex Colors

```bash
go-forge-logos "HEX" -c "#ff0055"
go-forge-logos "GRADIENT" -g "#00ff00,#ff00ff"
```

### Multi-Color

```bash
go-forge-logos "MULTI" -c "red,green,blue"
```

---

## 🛠️ Advanced Usage

### Pipe Input

```bash
echo "Piped Text" | go-forge-logos -f block -c green
```

### Script Integration

```bash
#!/bin/bash
go-forge-logos "DEPLOYING" --animate --style neon --speed 100
# ... deployment commands ...
go-forge-logos "SUCCESS" -c green
```

### Build with Custom Version

```bash
go build -ldflags "-X main.Version=2.0.0" -o my-tool
./my-tool --version
# Output: go-forge-logos 2.0.0
```

---

## 📊 Examples Gallery

### Cyberpunk Neon
```bash
go-forge-logos "NEON CITY" --animate --style neon --speed 150
```

### High-Energy Glitch
```bash
go-forge-logos "SYSTEM ERROR" --animate --style glitch --speed 50
```

### Shimmering Slide
```bash
go-forge-logos "SHIMMER" --animate --style slide --speed 50 --gradient cyan,magenta
```

### Background + Foreground
```bash
go-forge-logos "BG TEST" -c black -b whiteBright -f tiny
```

---

## 🏗️ Development

### Run Tests

```bash
cd ../go  # Library directory
go test -v ./...
```

### Run Benchmarks

```bash
go test -bench=. -benchmem
```

### Run Showcase

```bash
go run showcase/main.go
```

---

## 🤝 Credits

This project is a high-performance Go implementation and expansion of the excellent [cfonts](https://github.com/dominikwilkowski/cfonts) library.

---

## 📄 License

GPL-3.0. See the [LICENSE](../go/LICENSE) file for details.

---

<div align="center">

**Built with ⚡ using Go**

[Report Bug](https://github.com/MarwanMohsenAhmed/go-forge-logos/issues) · [Request Feature](https://github.com/MarwanMohsenAhmed/go-forge-logos/issues)

</div>
