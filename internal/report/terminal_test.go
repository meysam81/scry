package report

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/meysam81/scry/internal/model"
)

func sampleResult() *model.CrawlResult {
	return &model.CrawlResult{
		SeedURL: "https://example.com",
		Pages: []*model.Page{
			{URL: "https://example.com", StatusCode: 200},
			{URL: "https://example.com/about", StatusCode: 200},
		},
		Issues: []model.Issue{
			{
				CheckName: "health/4xx",
				Severity:  model.SeverityCritical,
				Message:   "Page returned status 404",
				URL:       "https://example.com/broken",
			},
			{
				CheckName: "seo/title-length",
				Severity:  model.SeverityWarning,
				Message:   "Title length is 25 characters (recommended: 30-60)",
				URL:       "https://example.com/about",
			},
			{
				CheckName: "perf/large-image",
				Severity:  model.SeverityInfo,
				Message:   "Image exceeds 500KB",
				URL:       "https://example.com/gallery",
			},
		},
		CrawledAt: time.Now(),
		Duration:  12400 * time.Millisecond,
	}
}

func TestTerminalReporterBasicOutput(t *testing.T) {
	r := &TerminalReporter{}
	var buf bytes.Buffer

	err := r.Write(context.Background(), sampleResult(), &buf)
	if err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	out := buf.String()

	// Check key text appears in output.
	mustContain := []string{
		"Scry Audit Report",
		"https://example.com",
		"Critical",
		"Warning",
		"Info",
		"health/4xx",
		"Page returned status 404",
		"seo/title-length",
		"perf/large-image",
		"12.4s",
	}

	for _, want := range mustContain {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestTerminalReporterEmptyIssues(t *testing.T) {
	r := &TerminalReporter{}
	var buf bytes.Buffer

	result := &model.CrawlResult{
		SeedURL:   "https://empty.example.com",
		Pages:     nil,
		Issues:    nil,
		CrawledAt: time.Now(),
		Duration:  500 * time.Millisecond,
	}

	err := r.Write(context.Background(), result, &buf)
	if err != nil {
		t.Fatalf("Write() error on empty result: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Scry Audit Report") {
		t.Error("output missing header on empty result")
	}
	// Should not contain issue sections when there are no issues.
	if strings.Contains(out, "-- Critical Issues") {
		t.Error("output should not show Critical Issues section when there are none")
	}
}

func TestTerminalReporterLighthouseScores(t *testing.T) {
	r := &TerminalReporter{}
	var buf bytes.Buffer

	result := sampleResult()
	result.Lighthouse = []model.LighthouseResult{
		{
			URL:                "https://example.com",
			PerformanceScore:   85,
			AccessibilityScore: 92,
			BestPracticesScore: 88,
			SEOScore:           90,
		},
	}

	err := r.Write(context.Background(), result, &buf)
	if err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	out := buf.String()
	mustContain := []string{
		"Lighthouse Scores",
		"85",
		"92",
		"88",
		"90",
	}
	for _, want := range mustContain {
		if !strings.Contains(out, want) {
			t.Errorf("lighthouse output missing %q", want)
		}
	}

	// go-pretty uppercases header text, so check case-insensitively.
	upper := strings.ToUpper(out)
	headerKeywords := []string{"PERFORMANCE", "ACCESSIBILITY", "BEST PRACTICES", "SEO"}
	for _, kw := range headerKeywords {
		if !strings.Contains(upper, kw) {
			t.Errorf("lighthouse output missing header %q (case-insensitive)", kw)
		}
	}
}

func TestTerminalReporterNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	r := &TerminalReporter{}
	var buf bytes.Buffer

	err := r.Write(context.Background(), sampleResult(), &buf)
	if err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	out := buf.String()

	// ANSI escape sequences start with ESC (0x1b).
	if strings.Contains(out, "\x1b[") {
		t.Error("output contains ANSI escape sequences when NO_COLOR is set")
	}

	// Should still contain the text content.
	if !strings.Contains(out, "Scry Audit Report") {
		t.Error("output missing header when NO_COLOR is set")
	}
}

// colourEnv lists every variable the report's colouring depends on.
var colourEnv = []string{"NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "CI", "TTY_FORCE", "TERM", "COLORTERM"}

// setColourEnv removes every colour variable for the length of the test, then
// sets the given ones.
func setColourEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, name := range colourEnv {
		t.Setenv(name, "") // restored when the test ends
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("unset %s: %v", name, err)
		}
	}
	for name, value := range env {
		t.Setenv(name, value)
	}
}

// A buffer is not a terminal, so the report written to it must be plain text
// even when nothing asks for colour to be turned off.
func TestWritePlainWhenNotATerminal(t *testing.T) {
	setColourEnv(t, nil)

	r := &TerminalReporter{}
	var buf bytes.Buffer

	if err := r.Write(context.Background(), sampleResult(), &buf); err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	out := buf.String()
	if strings.Contains(out, "\x1b[") {
		t.Errorf("output to a non-terminal contains ANSI escape sequences:\n%q", out)
	}
	if !strings.Contains(out, "Scry Audit Report") {
		t.Error("output missing header")
	}
}

// The switches are read the way lipgloss v1 (termenv) read them.
func TestColorSwitches(t *testing.T) {
	tests := []struct {
		name          string
		env           map[string]string
		plain, forced bool
	}{
		{"nothing set", nil, false, false},
		{"NO_COLOR", map[string]string{"NO_COLOR": "1"}, true, false},
		{"NO_COLOR with any value", map[string]string{"NO_COLOR": "no"}, true, false},
		{"CLICOLOR=0", map[string]string{"CLICOLOR": "0"}, true, false},
		{"CLICOLOR=1", map[string]string{"CLICOLOR": "1"}, false, false},
		{"CI", map[string]string{"CI": "true"}, true, false},
		{"CI with any value", map[string]string{"CI": "false"}, true, false},
		{"CLICOLOR_FORCE", map[string]string{"CLICOLOR_FORCE": "1"}, false, true},
		{"CLICOLOR_FORCE with any value but 0", map[string]string{"CLICOLOR_FORCE": "yes"}, false, true},
		{"CLICOLOR_FORCE=0", map[string]string{"CLICOLOR_FORCE": "0"}, false, false},
		{"CLICOLOR_FORCE beats CLICOLOR=0", map[string]string{"CLICOLOR": "0", "CLICOLOR_FORCE": "1"}, false, true},
		{"CLICOLOR_FORCE beats CI", map[string]string{"CI": "true", "CLICOLOR_FORCE": "1"}, false, true},
		{"CLICOLOR_FORCE=0 does not beat CI", map[string]string{"CI": "true", "CLICOLOR_FORCE": "0"}, true, false},
		{"NO_COLOR beats CLICOLOR_FORCE", map[string]string{"NO_COLOR": "1", "CLICOLOR_FORCE": "1"}, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plain, forced := colorSwitches(func(name string) string { return tt.env[name] })
			if plain != tt.plain || forced != tt.forced {
				t.Errorf("colorSwitches(%v) = plain %v, forced %v; want plain %v, forced %v", tt.env, plain, forced, tt.plain, tt.forced)
			}
		})
	}
}

// What reaches the destination for each switch. TTY_FORCE makes the buffer
// count as a terminal, which is how a test can stand in for one.
func TestWriteFollowsColourSwitches(t *testing.T) {
	terminal := map[string]string{"TTY_FORCE": "1", "TERM": "xterm-256color"}
	tests := []struct {
		name   string
		env    map[string]string
		styled bool
	}{
		{"terminal", nil, true},
		{"terminal, NO_COLOR", map[string]string{"NO_COLOR": "1"}, false},
		{"terminal, CLICOLOR=0", map[string]string{"CLICOLOR": "0"}, false},
		{"terminal, CI", map[string]string{"CI": "true"}, false},
		{"terminal, CLICOLOR=0 and CLICOLOR_FORCE", map[string]string{"CLICOLOR": "0", "CLICOLOR_FORCE": "1"}, true},
		{"terminal, CI and CLICOLOR_FORCE", map[string]string{"CI": "true", "CLICOLOR_FORCE": "1"}, true},
		{"not a terminal, CLICOLOR_FORCE", map[string]string{"TTY_FORCE": "", "CLICOLOR_FORCE": "1"}, true},
		{"not a terminal, CLICOLOR_FORCE=yes", map[string]string{"TTY_FORCE": "", "CLICOLOR_FORCE": "yes"}, true},
		{"not a terminal, CI and CLICOLOR_FORCE", map[string]string{"TTY_FORCE": "", "CI": "true", "CLICOLOR_FORCE": "1"}, true},
		{"not a terminal, NO_COLOR and CLICOLOR_FORCE", map[string]string{"TTY_FORCE": "", "NO_COLOR": "1", "CLICOLOR_FORCE": "1"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := map[string]string{}
			for name, value := range terminal {
				env[name] = value
			}
			for name, value := range tt.env {
				env[name] = value
			}
			setColourEnv(t, env)

			var buf bytes.Buffer
			if err := (&TerminalReporter{}).Write(context.Background(), sampleResult(), &buf); err != nil {
				t.Fatalf("Write() error: %v", err)
			}
			if got := strings.Contains(buf.String(), "\x1b["); got != tt.styled {
				t.Errorf("styled = %v, want %v", got, tt.styled)
			}
		})
	}
}
