package update

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/kojio145/configchief/internal/fsx"
)

// The downloaded exe takes the place of the running one (spec 14.11.1).
// Windows lets a running exe be renamed (and moved within its drive), not
// deleted: the running one goes to the folder old by the name of its
// version, and the downloaded one takes the name the running one had, or
// keeps its own when the running one was named by its version too. Nothing
// here talks to the network.

// FileSHA256 is the SHA-256 of a file, in hexadecimal.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Swapped is what Swap did: Undo puts both files back.
type Swapped struct {
	Running string // the path of the new exe now: the one to start
	Kept    string // the path the running exe has now (in the folder old)
	was     string // the path the running exe had
	from    string // the path the downloaded exe had
}

// OldDir is the folder, beside the running exe, the replaced exe goes to.
const OldDir = "old"

// versioned is a name a downloaded release is saved under
// (ConfigChief-v1.3.0.exe; FileName).
var versioned = regexp.MustCompile(`(?i)^ConfigChief-v[0-9][0-9A-Za-z._-]*\.exe$`)

// Swap moves the running exe to old\ConfigChief-v<current>.exe (the folder
// old is made when it is not there; a file of that name in it is of the
// same version and is replaced: no _2) and puts the downloaded exe in its
// place: by the name the running one had, or, when that was the name of a
// version (ConfigChief-v1.6.0.exe), by its own name (ConfigChief-v1.6.2.exe),
// so that the name tells the version. The downloaded file is checked
// against the SHA-256 it had when it was downloaded, and has to be in the
// folder of the running exe.
func Swap(running, downloaded, wantSHA, current string) (*Swapped, error) {
	if downloaded == "" {
		return nil, errors.New("この起動の間にダウンロードした最新版がありません。先に「最新版をダウンロード」を押してください")
	}
	if !sameDir(filepath.Dir(running), filepath.Dir(downloaded)) {
		return nil, fmt.Errorf("ダウンロードした exe（%s）が、今の exe と同じフォルダにありません。ConfigChief を閉じて、手で置き換えてください", downloaded)
	}
	if strings.EqualFold(filepath.Clean(running), filepath.Clean(downloaded)) {
		return nil, errors.New("ダウンロードした exe が、今動いている exe そのものです")
	}
	got, err := FileSHA256(downloaded)
	if err != nil {
		return nil, fmt.Errorf("ダウンロードした exe を読めません（%s）", fsx.Why(err))
	}
	if wantSHA == "" || !strings.EqualFold(got, wantSHA) {
		return nil, errors.New("ダウンロードした exe が、ダウンロードしたときと変わっています。もう一度「最新版をダウンロード」を押してください")
	}
	oldDir := filepath.Join(filepath.Dir(running), OldDir)
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		return nil, fmt.Errorf("今の exe を移す %s フォルダを作れません（%s）", oldDir, fsx.Why(err))
	}
	kept := filepath.Join(oldDir, FileName(current))
	if st, err := os.Lstat(kept); err == nil {
		if st.IsDir() {
			return nil, fmt.Errorf("%s がフォルダなので、今の exe を移せません", kept)
		}
		if err := os.Remove(kept); err != nil {
			return nil, fmt.Errorf("old フォルダの %s を置き換えられません（%s）", filepath.Base(kept), fsx.Why(err))
		}
	}
	target := running
	if versioned.MatchString(filepath.Base(running)) {
		target = downloaded
	}
	if err := os.Rename(running, kept); err != nil {
		return nil, fmt.Errorf("今の exe の名前を変えられません（%s）", fsx.Why(err))
	}
	if target != downloaded {
		if err := os.Rename(downloaded, target); err != nil {
			if back := os.Rename(kept, running); back != nil {
				return nil, fmt.Errorf("新しい exe を置けず（%s）、今の exe も戻せませんでした（%s）。%s を %s に戻してください", fsx.Why(err), fsx.Why(back), kept, running)
			}
			return nil, fmt.Errorf("新しい exe を置けません（%s）", fsx.Why(err))
		}
	}
	return &Swapped{Running: target, Kept: kept, was: running, from: downloaded}, nil
}

// Undo puts the files back as they were before Swap.
func (s *Swapped) Undo() error {
	if s.Running != s.from {
		if err := os.Rename(s.Running, s.from); err != nil {
			return fmt.Errorf("新しい exe を元の名前に戻せません（%s）", fsx.Why(err))
		}
	}
	if err := os.Rename(s.Kept, s.was); err != nil {
		return fmt.Errorf("今の exe を戻せません（%s）。%s を %s に戻してください", fsx.Why(err), s.Kept, s.was)
	}
	return nil
}
