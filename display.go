package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/fatih/color"
)

var (
	bannerColor = color.New(color.FgHiMagenta, color.Bold)
	tagline     = color.New(color.FgHiCyan)
	indexColor  = color.New(color.FgHiYellow, color.Bold)
	timeColor   = color.New(color.FgHiBlack)
	dimColor    = color.New(color.FgHiBlack)
	accentColor = color.New(color.FgHiGreen, color.Bold)
	warnColor   = color.New(color.FgHiYellow, color.Bold)
	errorColor  = color.New(color.FgHiRed, color.Bold)
	debugColor  = color.New(color.FgHiBlack)
	sourceColor = color.New(color.FgHiBlue)
	sepColor    = color.New(color.FgHiBlack)

	msgColors = []*color.Color{
		color.New(color.FgHiWhite),
		color.New(color.FgHiGreen),
		color.New(color.FgHiCyan),
		color.New(color.FgHiMagenta),
		color.New(color.FgHiYellow),
		color.New(color.FgHiBlue),
	}

	levelPrefixes = map[string]struct {
		icon  string
		color *color.Color
	}{
		"info":  {"~", color.New(color.FgHiCyan, color.Bold)},
		"warn":  {"!", warnColor},
		"error": {"x", errorColor},
		"debug": {"?", debugColor},
		"party": {"*", color.New(color.FgHiMagenta, color.Bold)},
	}

	sparkles = []string{
		">>", "=>", "->", "::", "~~", "**", "##", "++", "//", "..",
	}

	milestones = map[int64]string{
		1:    "first blood",
		10:   "double digits baby",
		25:   "quarter century of logs",
		50:   "halfway to 100, keep going",
		69:   "nice",
		100:  "triple digits! you're a logging machine",
		256:  "one byte of logs",
		420:  "blaze it (logging edition)",
		500:  "500 logs. this is your life now",
		1000: "congrats you have mass produced one thousand logs",
		1337: "l33t logger status achieved",
	}
)

func printBanner() {
	lines := []string{
		"",
		"      ___  _   _ ___  ___ ___       _    ___   ___  ___ ___ ___  ",
		"     / __|| | | | _ \\| __| _ \\ ___ | |  / _ \\ / __|| __| __| _ \\ ",
		"     \\__ \\| |_| |  _/| _||   /|___|| |_| (_) | (_ || _|| _||   / ",
		"     |___/ \\___/|_|  |___|_|_\\     |____\\___/ \\___||___|___|_|_\\ ",
		"",
	}
	for _, l := range lines {
		bannerColor.Println(l)
	}
	tagline.Println("     beam your logs from anywhere on earth (or space, we don't judge)")
	fmt.Println()
}

func printListening(port string) {
	accentColor.Printf("     [LIVE] ")
	fmt.Printf("locked and loaded on port ")
	accentColor.Println(port)
	fmt.Println()
	dimColor.Println("     POST /        {\"message\": \"...\"}           required")
	dimColor.Println("                   {\"timestamp\": \"...\"}         optional, auto-fills UTC")
	dimColor.Println("                   {\"source\": \"...\"}            optional, origin label")
	dimColor.Println("                   {\"level\": \"info|warn|error|debug|party\"}")
	dimColor.Println("     GET  /health  are we still alive?")
	fmt.Println()
	sepColor.Println("     " + strings.Repeat("~", 55))
	fmt.Println()
	dimColor.Println("     waiting for logs...")
	fmt.Println()
}

func printLogEntry(id int64, msg LogMessage) {
	ts, err := time.Parse(time.RFC3339, msg.Timestamp)
	var timeStr string
	if err != nil {
		timeStr = msg.Timestamp
	} else {
		timeStr = ts.Format("15:04:05")
	}

	sparkle := sparkles[int(id)%len(sparkles)]
	msgColor := msgColors[int(id)%len(msgColors)]

	level := strings.ToLower(msg.Level)
	if lp, ok := levelPrefixes[level]; ok {
		lp.color.Printf("  %s ", lp.icon)
	} else {
		dimColor.Printf("  %s ", sparkle)
	}

	indexColor.Printf("#%-4d ", id)
	timeColor.Printf("%s ", timeStr)

	if msg.Source != "" {
		sourceColor.Printf("[%s] ", msg.Source)
	}

	if level == "error" {
		errorColor.Println(msg.Message)
	} else if level == "warn" {
		warnColor.Println(msg.Message)
	} else if level == "debug" {
		debugColor.Println(msg.Message)
	} else if level == "party" {
		msgColor.Println(msg.Message + " ~*~")
	} else {
		msgColor.Println(msg.Message)
	}

	if text, ok := milestones[id]; ok {
		printMilestone(id, text)
	}
}

func printMilestone(id int64, text string) {
	fmt.Println()
	c := color.New(color.FgHiMagenta, color.Bold)
	c.Printf("     >>> log #%d: %s <<<", id, text)
	fmt.Println()
	fmt.Println()
}

func pickQuip() string {
	quips := []string{
		"logged and loaded",
		"another one bites the log",
		"log acquired",
		"yoink",
		"safely yelled into the void",
		"transmitted successfully across the wire",
		"your log has been noted by the council",
		"added to the permanent record",
		"beamed up",
		"log go brrr",
	}
	return quips[rand.Intn(len(quips))]
}
