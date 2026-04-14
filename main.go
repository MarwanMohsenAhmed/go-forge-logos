package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/MarwanMohsenAhmed/go-cofont"
)

// Version is set via ldflags at build time.
// Usage: go build -ldflags "-X main.Version=1.4.0"
var Version = "dev"

var valueFlags = map[string]bool{
	"-f": true, "-font": true,
	"-a": true, "-align": true,
	"-c": true, "-colors": true,
	"-g": true, "-gradient": true,
	"-b": true, "-background": true,
	"-s": true, "-letter-spacing": true,
	"-h": true, "-line-height": true,
	"-m": true, "-max-length": true,
	"--speed": true, "--style": true,
}

func main() {
	// 1. Pre-process arguments to allow flags anywhere
	var flagArgs []string
	var textParts []string
	rawArgs := os.Args[1:]

	for i := 0; i < len(rawArgs); i++ {
		arg := rawArgs[i]
		if strings.HasPrefix(arg, "-") {
			flagArgs = append(flagArgs, arg)
			if !strings.Contains(arg, "=") && valueFlags[strings.ToLower(arg)] && i+1 < len(rawArgs) && !strings.HasPrefix(rawArgs[i+1], "-") {
				flagArgs = append(flagArgs, rawArgs[i+1])
				i++
			}
		} else {
			textParts = append(textParts, arg)
		}
	}

	opts := cofonts.DefaultOptions()
	fs := flag.NewFlagSet("go-forge-logos", flag.ExitOnError)

	// Existing Flags
	font := fs.String("font", opts.Font, "Font name")
	fs.StringVar(font, "f", opts.Font, "Font name (shorthand)")
	align := fs.String("align", opts.Align, "Alignment (left, center, right)")
	fs.StringVar(align, "a", opts.Align, "Alignment (shorthand)")
	colors := fs.String("colors", "system", "Comma-separated colors")
	fs.StringVar(colors, "c", "system", "Comma-separated colors (shorthand)")
	gradient := fs.String("gradient", "", "Comma-separated gradient colors")
	fs.StringVar(gradient, "g", "", "Comma-separated gradient colors (shorthand)")
	independent := fs.Bool("independent", opts.IndependentGradient, "Independent gradient")
	fs.BoolVar(independent, "i", opts.IndependentGradient, "Independent gradient (shorthand)")
	transition := fs.Bool("transition", opts.TransitionGradient, "Transition gradient")
	fs.BoolVar(transition, "t", opts.TransitionGradient, "Transition gradient (shorthand)")
	background := fs.String("background", opts.Background, "Background color")
	fs.StringVar(background, "b", opts.Background, "Background color (shorthand)")
	letterSpacing := fs.Int("letter-spacing", opts.LetterSpacing, "Letter spacing")
	fs.IntVar(letterSpacing, "s", opts.LetterSpacing, "Letter spacing (shorthand)")
	lineHeight := fs.Int("line-height", opts.LineHeight, "Line height")
	fs.IntVar(lineHeight, "h", opts.LineHeight, "Line height (shorthand)")
	spaceless := fs.Bool("spaceless", opts.Spaceless, "No space between characters")
	maxLength := fs.Int("max-length", opts.MaxLength, "Maximum characters per line")
	fs.IntVar(maxLength, "m", opts.MaxLength, "Maximum characters per line (shorthand)")
	raw := fs.Bool("raw", opts.RawMode, "Raw ANSI output")
	fs.BoolVar(raw, "r", opts.RawMode, "Raw ANSI output (shorthand)")
	showVersion := fs.Bool("version", false, "Display version")
	fs.BoolVar(showVersion, "v", false, "Display version (shorthand)")

	// Animation Flags
	animate := fs.Bool("animate", false, "Enable animation mode")
	fs.BoolVar(animate, "n", false, "Enable animation mode (shorthand)")
	speed := fs.Int("speed", 100, "Animation speed in milliseconds")
	style := fs.String("style", "rainbow", "Animation style (rainbow, slide, pulse, neon, glitch, blink)")

	fs.Usage = func() {
		logoOpts := cofonts.DefaultOptions()
		logoOpts.Colors = []string{"cyan"}
		logo, _ := cofonts.Render("FORGE", logoOpts)
		fmt.Fprint(os.Stderr, logo)
		fmt.Fprintln(os.Stderr, "\nSexy fonts and logos for the console. Premium Animations.\n")
		fmt.Fprintln(os.Stderr, "USAGE:")
		fmt.Fprintln(os.Stderr, "  go-forge-logos \"Text\" [options]")
		fmt.Fprintln(os.Stderr, "  go-forge-logos [options] \"Text\"\n")
		fmt.Fprintln(os.Stderr, "OPTIONS:")
		fs.PrintDefaults()
	}

	fs.Parse(flagArgs)

	if *showVersion {
		fmt.Printf("go-forge-logos %s\n", Version)
		return
	}

	text := strings.Join(textParts, " ")
	if text == "" {
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			bytes, _ := io.ReadAll(os.Stdin)
			text = strings.TrimSpace(string(bytes))
		}
	}

	if text == "" {
		fs.Usage()
		os.Exit(0)
	}

	// Map flags to options
	opts.Font = strings.ToLower(*font)
	opts.Align = strings.ToLower(*align)
	opts.Colors = strings.Split(strings.ToLower(*colors), ",")
	if *gradient != "" {
		opts.Gradient = strings.Split(strings.ToLower(*gradient), ",")
	}
	opts.IndependentGradient = *independent
	opts.TransitionGradient = *transition
	opts.Background = strings.ToLower(*background)
	opts.LetterSpacing = *letterSpacing
	opts.LineHeight = *lineHeight
	opts.Spaceless = *spaceless
	opts.MaxLength = *maxLength
	opts.RawMode = *raw

	if !*animate {
		err := cofonts.Say(text, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Validate animation style before starting
	animationStyle := cofonts.AnimationStyle(*style)
	if !animationStyle.IsValid() {
		fmt.Fprintf(os.Stderr, "Error: invalid animation style %q. Valid options: %v\n", *style, cofonts.ValidAnimationStyles())
		os.Exit(1)
	}

	// ----------------------------------------------------
	// LIBRARY ANIMATION CALL
	// ----------------------------------------------------

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup cleanup on interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	err := cofonts.Animate(ctx, text, opts, animationStyle, time.Duration(*speed)*time.Millisecond)
	if err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "Animation Error: %v\n", err)
		os.Exit(1)
	}
}
