package ui

import (
	"fmt"
	"os"
)

const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Cyan    = "\033[36m"
	Magenta = "\033[35m"
	White   = "\033[37m"
	Blue    = "\033[34m"
)

const (
	BoxH  = "─"
	BoxV  = "│"
	BoxTL = "╔"
	BoxTR = "╗"
	BoxBL = "╚"
	BoxBR = "╝"
	Arrow = "→"
	Cross = "✗"
	Check = "✓"
	Info  = "ℹ"
	Dot   = "●"
)

func DisableColor() bool {
	return os.Getenv("NO_COLOR") != ""
}

func colorize(code, text string) string {
	if DisableColor() {
		return text
	}
	return code + text + Reset
}

func bold(text string) string {
	if DisableColor() {
		return text
	}
	return Bold + text + Reset
}

func PrintBanner(title string) {
	fmt.Println()
	fmt.Printf("%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s\n", colorize(Magenta, BoxTL), BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxTR)
	fmt.Printf("%s%s%s %s%s%s%s %s%s%s%s%s\n", colorize(White, BoxV), colorize(Magenta, "  "), colorize(Bold, title), colorize(White, "  "), colorize(Magenta, BoxV))
	fmt.Printf("%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s%s\n", colorize(Magenta, BoxBL), BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxH, BoxBR)
	fmt.Println()
}

func PrintSection(title string) {
	fmt.Println(colorize(White, "\n"+BoxTL+BoxH+" "+title+" "+BoxH+BoxTR))
}

func PrintInfo(label, value string) {
	fmt.Printf("%s %s %s %s\n", BoxV, colorize(Cyan, label), colorize(White, value), BoxV)
}

func PrintSuccess(msg string) {
	fmt.Println(colorize(Green, Check+" "+msg))
}

func PrintError(msg string) {
	fmt.Println(colorize(Red, Cross+" "+msg))
}

func PrintWarn(msg string) {
	fmt.Println(colorize(Yellow, Info+" "+msg))
}

func PrintStatus(msg string) {
	fmt.Println(colorize(Blue, Dot+" "+msg))
}

func PrintPrompt(label string) {
	fmt.Print(colorize(Cyan, BoxV+" "+label+" "+BoxV+" "))
}
