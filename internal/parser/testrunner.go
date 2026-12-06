package parser

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mikey/faultline/internal/event"
)

var (
	jestFailRe     = regexp.MustCompile(`(?i)^FAIL\s+(\S+)`)
	jestAtRe       = regexp.MustCompile(`^\s*at\s+(?:.*?\s+)?\(?((?:[A-Za-z]:)?[^()\s]+?\.(?:js|jsx|ts|tsx|mjs|cjs)):(\d+)(?::\d+)?\)?`)
	pytestFailRe   = regexp.MustCompile(`(?i)^(?:FAILED|ERROR)\s+(\S+?)(?:\s+-|$)`)
	pytestFileRe   = regexp.MustCompile(`((?:[A-Za-z]:)?[^\s:]+?\.py):(\d+)(?::\d+)?`)
	pytestAssertRe = regexp.MustCompile(`^E\s+(.*)$`)
	goFailRe       = regexp.MustCompile(`^--- FAIL:\s+(\S+)`)
	goFileRe       = regexp.MustCompile(`((?:[A-Za-z]:)?[^\s:]+?_test\.go):(\d+):`)
	goErrorRe      = regexp.MustCompile(`^\s*(?:Error Trace|Error):\s*(.*)$`)
	vitestFailRe   = regexp.MustCompile(`(?i)^\s*[×x✗]\s+(.+)$`)
)

// TestRunner parses jest, vitest, pytest, and go test failure output.
type TestRunner struct {
	source  string
	current *pendingTest
}

type pendingTest struct {
	typ        string
	message    string
	file       string
	line       int
	stackLines []string
	raw        strings.Builder
}

func NewTestRunner(source string) *TestRunner {
	return &TestRunner{source: source}
}

func (p *TestRunner) Feed(line string) []*event.Event {
	line = strings.TrimRight(line, "\r")
	trimmed := strings.TrimSpace(line)

	if p.current != nil {
		if trimmed == "" {
			p.current.raw.WriteByte('\n')
			return nil
		}
		if isTestContinuation(trimmed, p.current) {
			p.append(line, trimmed)
			return nil
		}
		var out []*event.Event
		if ev := p.finish(); ev != nil {
			out = append(out, ev)
		}
		if started := p.start(line, trimmed); started {
			return out
		}
		return out
	}
	_ = p.start(line, trimmed)
	return nil
}

func (p *TestRunner) Flush() []*event.Event {
	if ev := p.finish(); ev != nil {
		return []*event.Event{ev}
	}
	return nil
}

func (p *TestRunner) start(line, trimmed string) bool {
	if m := jestFailRe.FindStringSubmatch(trimmed); m != nil {
		p.current = &pendingTest{
			typ:     "TestFailure",
			message: "FAIL " + m[1],
			file:    m[1],
		}
		p.current.raw.WriteString(line)
		p.current.raw.WriteByte('\n')
		return true
	}
	if m := goFailRe.FindStringSubmatch(trimmed); m != nil {
		p.current = &pendingTest{
			typ:     "TestFailure",
			message: "FAIL " + m[1],
		}
		p.current.raw.WriteString(line)
		p.current.raw.WriteByte('\n')
		return true
	}
	if m := pytestFailRe.FindStringSubmatch(trimmed); m != nil {
		msg := m[1]
		file := msg
		if i := strings.Index(msg, "::"); i >= 0 {
			file = msg[:i]
		}
		p.current = &pendingTest{
			typ:     "TestFailure",
			message: "FAILED " + msg,
			file:    file,
		}
		p.current.raw.WriteString(line)
		p.current.raw.WriteByte('\n')
		return true
	}
	if m := vitestFailRe.FindStringSubmatch(line); m != nil && looksLikeTestName(m[1]) {
		p.current = &pendingTest{
			typ:     "TestFailure",
			message: strings.TrimSpace(m[1]),
		}
		p.current.raw.WriteString(line)
		p.current.raw.WriteByte('\n')
		return true
	}
	return false
}

func (p *TestRunner) append(line, trimmed string) {
	p.current.raw.WriteString(line)
	p.current.raw.WriteByte('\n')
	p.current.stackLines = append(p.current.stackLines, line)

	if m := jestAtRe.FindStringSubmatch(trimmed); m != nil {
		if p.current.file == "" || strings.HasSuffix(m[1], "_test.go") || strings.Contains(m[1], ".test.") || strings.Contains(m[1], ".spec.") {
			p.current.file = m[1]
			p.current.line, _ = strconv.Atoi(m[2])
		} else if p.current.line == 0 {
			p.current.file = m[1]
			p.current.line, _ = strconv.Atoi(m[2])
		}
	}
	if m := goFileRe.FindStringSubmatch(trimmed); m != nil {
		p.current.file = m[1]
		p.current.line, _ = strconv.Atoi(m[2])
	}
	if m := pytestFileRe.FindStringSubmatch(trimmed); m != nil && p.current.line == 0 {
		p.current.file = m[1]
		p.current.line, _ = strconv.Atoi(m[2])
	}
	if m := pytestAssertRe.FindStringSubmatch(trimmed); m != nil {
		p.current.message = strings.TrimSpace(m[1])
		if p.current.typ == "" {
			p.current.typ = "AssertionError"
		}
	}
	if m := goErrorRe.FindStringSubmatch(trimmed); m != nil && m[1] != "" {
		p.current.message = strings.TrimSpace(m[1])
	}
}

func (p *TestRunner) finish() *event.Event {
	if p.current == nil {
		return nil
	}
	cur := p.current
	p.current = nil
	msg := strings.TrimSpace(cur.message)
	if msg == "" {
		msg = "test failure"
	}
	typ := cur.typ
	if typ == "" {
		typ = "TestFailure"
	}
	file := cur.file
	if file != "" {
		file = filepath.Clean(file)
	}
	stack := strings.TrimRight(strings.Join(cur.stackLines, "\n"), "\n")
	return &event.Event{
		Source:   p.source,
		Time:     time.Now(),
		Type:     typ,
		Message:  msg,
		File:     file,
		Line:     cur.line,
		Severity: event.SeverityError,
		Stack:    stack,
		Raw:      strings.TrimRight(cur.raw.String(), "\n"),
	}
}

func isTestContinuation(trimmed string, cur *pendingTest) bool {
	if cur == nil {
		return false
	}
	if jestFailRe.MatchString(trimmed) || goFailRe.MatchString(trimmed) || pytestFailRe.MatchString(trimmed) {
		return false
	}
	if strings.HasPrefix(trimmed, "PASS ") || strings.HasPrefix(trimmed, "ok ") {
		return false
	}
	if strings.HasPrefix(trimmed, "=== ") || strings.HasPrefix(trimmed, "--- PASS:") {
		return false
	}
	return true
}

func looksLikeTestName(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 3 || len(s) > 200 {
		return false
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "http") || strings.HasPrefix(lower, "error") {
		return false
	}
	return true
}
