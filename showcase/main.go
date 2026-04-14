package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func runCLI(args ...string) {
	cmd := exec.Command("go", append([]string{"run", "main.go"}, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		fmt.Printf("\n[Error running CLI with args %v: %v]\n", args, err)
	}
}

func section(title string) {
	fmt.Printf("\n\n%s\n", strings.Repeat("=", 60))
	fmt.Printf("  SHOWCASE: %s\n", title)
	fmt.Printf("%s\n\n", strings.Repeat("=", 60))
}

func main() {
	section("1. ALL FONTS")
	fonts := []string{
		"block", "slick", "tiny", "grid", "pallet", "shade",
		"chrome", "simple", "simpleblock", "3d", "simple3d", "huge", "console",
	}

	for _, f := range fonts {
		fmt.Printf("--> Font: %s\n", f)
		runCLI(f, "-f", f, "-c", "cyan")
	}

	section("2. ALIGNMENTS")
	aligns := []string{"left", "center", "right"}
	for _, a := range aligns {
		fmt.Printf("--> Alignment: %s\n", a)
		runCLI("ALIGN "+strings.ToUpper(a), "-a", a, "-f", "tiny", "-c", "greenBright", "-m", "60")
	}

	section("3. COLORS & BACKGROUNDS")
	fmt.Println("--> Multi-color text")
	runCLI("MULTI COLOR", "-c", "red,green,blue", "-f", "simple")

	fmt.Println("--> Hex Colors (#FF0055)")
	runCLI("HEX COLOR", "-c", "#ff0055", "-f", "simple")

	fmt.Println("--> Background (Black on White)")
	runCLI("BG COLOR", "-c", "black", "-b", "whiteBright", "-f", "tiny")

	section("4. GRADIENTS")
	fmt.Println("--> Horizontal Gradient (Cyan to Magenta)")
	runCLI("GRADIENT", "-g", "cyan,magenta", "-f", "block")

	fmt.Println("--> Transition Gradient (Multi-line)")
	runCLI("TRANSITION|GRADIENT|TEST", "-g", "yellow,red", "-t", "-f", "block")

	fmt.Println("--> Independent Gradient (Per-line)")
	runCLI("LINE ONE|LINE TWO", "-g", "blue,green", "-i", "-f", "block")

	section("5. TYPOGRAPHY")
	fmt.Println("--> Letter Spacing (5)")
	runCLI("SPACE", "-s", "5", "-f", "tiny", "-c", "yellow")

	fmt.Println("--> Line Height (3)")
	runCLI("LINE|HEIGHT", "-h", "3", "-f", "tiny", "-c", "magenta")

	fmt.Println("--> Spaceless Mode")
	runCLI("SPACELESS", "--spaceless", "-f", "simple", "-c", "cyanBright")

	section("6. TEXT WRAPPING")
	fmt.Println("--> Max Length (20)")
	runCLI("This is a very long text that should be wrapped around twenty characters.", "-m", "20", "-f", "tiny", "-c", "red")

	section("7. PIPED INPUT")
	fmt.Println("--> Echoing text to CLI")
	pipeCmd := "echo \"Piped Input Test\" | go run main.go -f tiny -c green"
	var cmd *exec.Cmd
	if os.Getenv("OS") == "Windows_NT" {
		cmd = exec.Command("cmd", "/C", pipeCmd)
	} else {
		cmd = exec.Command("sh", "-c", pipeCmd)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()

	fmt.Printf("\n\n%s\n", strings.Repeat("*", 60))
	fmt.Println("   FULL SHOWCASE COMPLETE")
	fmt.Printf("%s\n\n", strings.Repeat("*", 60))
}
