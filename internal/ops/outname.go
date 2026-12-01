package ops

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/kojio145/configchief/internal/project"
)

// The folder of one run under out/ (spec 4). Two runs within the same
// second must not write into one folder (a delivery would then mix the
// configurations of one run with the check results of the other), so a
// run whose folder is already there gets "_2", "_3"… One run asks for its
// folder many times with the same time; it gets the same folder each time.
var (
	outMu    sync.Mutex
	outNames = map[string]string{}
	outMade  = map[string]bool{} // the folders outDir made itself
)

// outDirMade tells whether a folder under out/ was made by outDir in this
// run of the tool (and was not there before): a step that fails may take
// such a folder away again.
func (e *Env) outDirMade(dir string) bool {
	outMu.Lock()
	defer outMu.Unlock()
	return outMade[e.Proj.Dir+"\x00"+dir]
}

// outDirFresh tells whether a folder under out/ was made by outDir in this
// run of the tool and holds no file yet: the step that asked for it may take
// the whole folder away when it fails.
func (e *Env) outDirFresh(dir string) bool {
	return e.outDirMade(dir) && !holdsFile(e.Proj.Path(dir))
}

// dropEmptyOut takes a folder outDir made away again when no file was
// written into it: a step that fails after it asked for its folder leaves
// no empty folder in the list of the outputs (spec 14.30.4).
func (e *Env) dropEmptyOut(dir string) {
	if dir != "" && e.outDirFresh(dir) {
		_ = os.RemoveAll(e.Proj.Path(dir))
	}
}

// holdsFile tells whether a folder holds a file, at any depth.
func holdsFile(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

// outDir gives "out/<stamp>" (or "out/<stamp>_<n>") for the run at now, and
// makes the folder: a name that is only decided could be taken by another
// run of the same second (another window, the command line) before the
// first file is written. A step that writes nothing asks outDirName.
func (e *Env) outDir(now time.Time) string {
	key := e.Proj.Dir + "\x00" + now.Format(time.RFC3339Nano)
	outMu.Lock()
	defer outMu.Unlock()
	if d, ok := outNames[key]; ok {
		return d
	}
	base := "out/" + project.Stamp(now)
	d := base
	_ = os.MkdirAll(e.Proj.Path("out"), 0o755)
	for n := 2; n < 1000; n++ {
		// Mkdir fails when the folder is there: the name is taken and
		// made in one step.
		err := os.Mkdir(e.Proj.Path(d), 0o755)
		if err == nil {
			outMade[e.Proj.Dir+"\x00"+d] = true
		}
		if err == nil || !os.IsExist(err) {
			// A folder that cannot be made is told by the step that writes
			// into it.
			break
		}
		d = fmt.Sprintf("%s_%d", base, n)
	}
	outNames[key] = d
	return d
}

// outDirName gives the folder outDir would give for the run at now, and
// makes nothing: for a run that writes nothing (a check on a screen), or
// has not written yet.
func (e *Env) outDirName(now time.Time) string {
	key := e.Proj.Dir + "\x00" + now.Format(time.RFC3339Nano)
	outMu.Lock()
	defer outMu.Unlock()
	if d, ok := outNames[key]; ok {
		return d
	}
	base := "out/" + project.Stamp(now)
	d := base
	for n := 2; n < 1000; n++ {
		if _, err := os.Stat(e.Proj.Path(d)); os.IsNotExist(err) {
			break
		}
		d = fmt.Sprintf("%s_%d", base, n)
	}
	return d
}
