package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kojio145/configchief/internal/fsx"
)

// NowFile keeps the step a case stood at when its steps were last told on a
// screen, as the menu shows it ("2-1. 新旧対照表（機器）"): one line. The list
// of the cases reads it for the cases that are not open; nothing is counted
// for the list (spec 14.31.7).
const NowFile = "state/now.txt"

// flowSteps are the big steps of a case, a screen each, with the steps of
// Progress done on each: the page numbers its menu by the same list (flow
// in app.js; spec 14.25.1). The two are changed together.
func flowSteps(migration bool) [][]string {
	head := [][]string{{"newbook", "first"}}
	if migration {
		head = [][]string{{"old", "import"}, {"devices", "ifs", "book"}, {"judge"}}
	}
	return append(head, []string{"generate", "findings"}, []string{"logs"}, []string{"deliver"}, []string{"verify"})
}

// stepNumber gives the number of a step as the menu shows it: "3", or "2-1"
// for a step of a screen with several ("" = no step of the menu).
func stepNumber(migration bool, id string) string {
	for i, steps := range flowSteps(migration) {
		for k, s := range steps {
			if s != id {
				continue
			}
			if len(steps) > 1 {
				return fmt.Sprintf("%d-%d", i+1, k+1)
			}
			return fmt.Sprint(i + 1)
		}
	}
	return ""
}

// Now gives the step the case stands at, as the menu shows it: the step the
// next thing to do belongs to ("" = none: the count is being made, the
// draft of the table waits to be saved, or the steps are through, which
// reads "ひととおり済み").
func (p *Progress) Now(migration bool) string {
	if p == nil || p.Next == nil {
		return ""
	}
	if p.Next.Page == "" {
		if p.Next.Text == doneText {
			return "ひととおり済み"
		}
		return ""
	}
	for _, s := range p.Steps {
		if s.Page == p.Next.Page && s.Act == p.Next.Act && (s.State == StepTodo || s.State == StepOptional) {
			if no := stepNumber(migration, s.ID); no != "" {
				return no + ". " + s.Label
			}
			return s.Label
		}
	}
	return ""
}

// NoteNow keeps the step the case stands at in NowFile, when there is one to
// tell and it is not the one kept. A case that is only read gets no file,
// and a file that cannot be written is no error: the list of the cases then
// shows what was kept before, or nothing.
func (e *Env) NoteNow(p *Progress) {
	now := p.Now(e.Proj.Config.Kind != "new")
	if now == "" || e.Proj.ReadOnly || now == ReadNow(e.Proj.Dir) {
		return
	}
	path := e.Proj.Path(NowFile)
	if os.MkdirAll(filepath.Dir(path), 0o755) == nil {
		_ = fsx.WriteAtomic(path, []byte(now+"\n"), 0o644)
	}
}

// maxNow is the longest line of NowFile the list shows, in characters (the
// file may have been written by hand).
const maxNow = 60

// ReadNow reads the step kept in NowFile of a case folder ("" = none). It
// reads one small file and looks at nothing else of the case.
func ReadNow(dir string) string {
	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(NowFile)))
	if err != nil {
		return ""
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	line, _, _ := strings.Cut(string(buf[:n]), "\n")
	line = strings.TrimSpace(strings.ToValidUTF8(line, ""))
	if r := []rune(line); len(r) > maxNow {
		line = string(r[:maxNow]) + "…"
	}
	return line
}
