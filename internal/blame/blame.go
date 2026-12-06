package blame

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Info is a single-line git blame summary.
type Info struct {
	Author  string `json:"author"`
	Email   string `json:"email"`
	Summary string `json:"summary"`
	When    string `json:"when"`
	Commit  string `json:"commit"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
}

// Line runs `git blame -L line,line --porcelain` for file in projectDir.
func Line(projectDir, file string, line int) Info {
	if line <= 0 {
		return Info{Error: "no line"}
	}
	file = strings.TrimSpace(file)
	if file == "" {
		return Info{Error: "no file"}
	}
	if projectDir != "" && !filepath.IsAbs(file) {
		file = filepath.Join(projectDir, file)
	}
	rel := file
	if projectDir != "" {
		if r, err := filepath.Rel(projectDir, file); err == nil {
			rel = r
		}
	}
	dir := projectDir
	if dir == "" {
		dir = filepath.Dir(file)
	}
	cmd := exec.Command("git", "-C", dir, "blame", "-L", fmt.Sprintf("%d,%d", line, line), "--porcelain", "--", rel)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return Info{Error: msg}
	}
	return parsePorcelain(stdout.String())
}

func parsePorcelain(out string) Info {
	info := Info{OK: true}
	lines := strings.Split(out, "\n")
	if len(lines) == 0 {
		return Info{Error: "empty blame"}
	}
	first := strings.Fields(lines[0])
	if len(first) > 0 {
		info.Commit = first[0]
		if len(info.Commit) > 8 {
			info.Commit = info.Commit[:8]
		}
	}
	var authorTime int64
	for _, line := range lines[1:] {
		if strings.HasPrefix(line, "author ") {
			info.Author = strings.TrimPrefix(line, "author ")
		} else if strings.HasPrefix(line, "author-mail ") {
			info.Email = strings.Trim(strings.TrimPrefix(line, "author-mail "), "<>")
		} else if strings.HasPrefix(line, "author-time ") {
			authorTime, _ = strconv.ParseInt(strings.TrimPrefix(line, "author-time "), 10, 64)
		} else if strings.HasPrefix(line, "summary ") {
			info.Summary = strings.TrimPrefix(line, "summary ")
		}
	}
	if authorTime > 0 {
		info.When = time.Unix(authorTime, 0).Local().Format("2006-01-02")
	}
	if info.Author == "" && info.Commit == "" {
		return Info{Error: "could not parse blame"}
	}
	return info
}
