package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/ops"
	"github.com/kojio145/configchief/internal/project"
)

// The place of the cases (spec 14.15): every case is a folder named after it
// under one place, projects next to the exe unless the user chose another.

// PlaceFolder is the name of the place next to the exe (spec 14.15.4).
const PlaceFolder = "projects"

// SampleFolder is the name of the folder of the sample case (spec 14.15.3).
const SampleFolder = "sample"

// DefaultPlace gives projects next to the exe ("" if the exe is not known).
func DefaultPlace() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Join(filepath.Dir(exe), PlaceFolder)
}

// placeDir gives the place the cases are made in.
func (s *Session) placeDir() string {
	if s.place != "" {
		return s.place
	}
	return s.base
}

// PlaceView is what the page of the cases shows of the place.
type PlaceView struct {
	Dir     string   `json:"dir"`
	Default bool     `json:"default"` // the place next to the exe
	Shared  string   `json:"shared"`  // why it is a shared place ("" = it is not)
	Cases   []Recent `json:"cases"`   // the cases in it, by name
	// Err: why the cases of the place could not be listed ("" = they were).
	Err string `json:"err"`
}

// placeWait is how long the list of the cases waits for a place on the
// network before it gives up (a place that does not answer would hold the
// start of the tool for the time the system waits).
var placeWait = 3 * time.Second

// Place tells the place of the cases and the cases in it.
func (s *Session) Place() PlaceView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.placeView()
}

func (s *Session) placeView() PlaceView {
	dir := s.placeDir()
	v := PlaceView{Dir: dir, Default: s.place == "", Cases: []Recent{}}
	if dir == "" {
		return v
	}
	if why := project.SharedPlace(dir); why != "" {
		v.Shared = why
	}
	list := func() []Recent { return listCases(s, dir) }
	if !networkPlace(dir) {
		v.Cases = list()
		return v
	}
	// A place on the network: listed aside, and given up on when it does
	// not answer in time.
	got := make(chan []Recent, 1)
	go func() { got <- list() }()
	select {
	case v.Cases = <-got:
	case <-time.After(placeWait):
		v.Err = "置き場所につながらないので、案件の一覧を読めません"
		v.Shared += "。今はつながらず、案件の一覧を読めません"
	}
	return v
}

// listCases lists the cases of a place. (A variable: a test puts a place
// that does not answer in its stead.)
var listCases = (*Session).casesIn

// casesIn lists the cases right under dir, by the name of their folder. A
// folder with a project.yaml that cannot be read is listed with the reason
// (spec 14.30.4); a folder without one is no case.
func (s *Session) casesIn(dir string) []Recent {
	out := []Recent{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, en := range entries {
		if !en.IsDir() || strings.HasPrefix(en.Name(), ".") {
			continue
		}
		sub := filepath.Join(dir, en.Name())
		if _, err := os.Stat(filepath.Join(sub, project.ConfigFile)); err != nil {
			continue
		}
		p, err := project.Open(sub)
		if err != nil {
			out = append(out, Recent{Dir: sub, Name: en.Name(), Err: s.cannotOpen(sub, err)})
			continue
		}
		name := p.Config.Name
		if name == "" {
			name = en.Name()
		}
		row := Recent{Dir: sub, Name: name, Kind: "更改"}
		if p.Config.Kind == "new" {
			row.Kind = "新規"
		}
		row.Step = ops.ReadNow(sub)
		// One look at one file: the list counts nothing of a case.
		for _, f := range []string{p.Config.Book, project.ConfigFile} {
			if st, err := os.Stat(filepath.Join(sub, f)); err == nil {
				row.Wrote = st.ModTime().Format("2006-01-02")
				break
			}
		}
		out = append(out, row)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(filepath.Base(out[i].Dir)) < strings.ToLower(filepath.Base(out[j].Dir))
	})
	return out
}

// SetPlace makes dir the place of the cases ("" = the one next to the exe).
func (s *Session) SetPlace(dir string) (PlaceView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir = strings.TrimSpace(dir)
	if dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return PlaceView{}, fmt.Errorf("%s を置き場所にできません（%s）", dir, fsx.Why(err))
		}
		if _, err := os.Stat(filepath.Join(abs, project.ConfigFile)); err == nil {
			return PlaceView{}, fmt.Errorf("%s は案件フォルダです。置き場所には、案件フォルダを並べる親のフォルダを選んでください", abs)
		}
		dir = abs
		if s.base != "" && sameDir(dir, s.base) {
			dir = ""
		}
	}
	s.update(func(f *settingsFile) { f.Place = dir })
	return s.placeView(), nil
}

// makePlace makes the place if it is not there yet, and tells plainly when
// it cannot be written.
func (s *Session) makePlace() (string, error) {
	dir := s.placeDir()
	if dir == "" {
		return "", errors.New("案件の置き場所が分かりません。「置き場所を変える」で選んでください")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", placeError(dir, err)
	}
	return dir, nil
}

func placeError(dir string, err error) error {
	return fmt.Errorf("置き場所 %s に書けません（%s）。ConfigChief.exe を書ける場所に置くか、「置き場所を変える」で選んでください", dir, fsx.Why(err))
}

// CaseDir gives the folder a new case named name is made in (spec 14.15.2):
// <place>\<name>. A folder of that name that has something in it is refused.
func (s *Session) CaseDir(name string) (dir, clean string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.caseDir(name)
}

func (s *Session) caseDir(name string) (dir, clean string, err error) {
	clean, err = project.CleanName(name)
	if err != nil {
		return "", "", err
	}
	place, err := s.makePlace()
	if err != nil {
		return "", "", err
	}
	if err := project.CheckPathLength(place, clean); err != nil {
		return "", "", err
	}
	dir = filepath.Join(place, clean)
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return "", "", fmt.Errorf("置き場所に、同じ名前のフォルダ（%s）があります。別の名前にしてください", dir)
	}
	return dir, clean, nil
}

// freeDir gives <place>\<name>, or <name>_2, _3 … when that is taken.
func freeDir(place, name string) string {
	dir := filepath.Join(place, name)
	for i := 2; ; i++ {
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			return dir
		}
		dir = filepath.Join(place, fmt.Sprintf("%s_%d", name, i))
	}
}

// NewCase makes a case named name in the place and opens it (spec 14.15.2).
func (s *Session) NewCase(name, kind string) (*Home, error) {
	dir, clean, err := s.CaseDir(name)
	if err != nil {
		return nil, err
	}
	return s.Create(dir, clean, kind)
}

// NewCaseFrom makes a case named name in the place with the settings of the
// case in from (spec 14.12.8, 14.15.2).
func (s *Session) NewCaseFrom(name, kind, from string, parts []string) (*Home, string, error) {
	dir, clean, err := s.CaseDir(name)
	if err != nil {
		return nil, "", err
	}
	return s.CreateFrom(dir, clean, kind, from, parts)
}

// NewSample makes the sample case in <place>\sample (spec 14.15.3).
func (s *Session) NewSample() (*Home, string, error) {
	s.mu.Lock()
	place, err := s.makePlace()
	s.mu.Unlock()
	if err != nil {
		return nil, "", err
	}
	return s.SampleCase(freeDir(place, SampleFolder))
}

// ImportHere spreads a case file in the place (spec 14.9.2, 14.15.3).
func (s *Session) ImportHere(path, password string) (*CaseImportView, error) {
	s.mu.Lock()
	place, err := s.makePlace()
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return s.CaseImport(path, password, place)
}

// SetDeliveryNames chooses the language of the names of the delivery set of
// the open case (spec 14.15.4) and gives the home again.
func (s *Session) SetDeliveryNames(lang string) (*Home, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.beginWrite()
	if err != nil {
		return nil, err
	}
	if _, err := e.SetDeliveryNames(lang, s.now()); err != nil {
		return nil, err
	}
	return s.home(e)
}

// MadePlace gives the place of the cases, made if it is not there yet (for
// opening it in the explorer).
func (s *Session) MadePlace() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.makePlace()
}

// RenameCase gives the open case a new name (spec 14.16.3): the folder is
// renamed in the folder it is in, and project.yaml takes the name. When the
// folder cannot be renamed, the case is opened again as it was and nothing
// changes.
func (s *Session) RenameCase(name string) (*Home, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil {
		return nil, errNoCase
	}
	if _, err := s.beginWrite(); err != nil {
		return nil, err
	}
	clean, err := project.CleanName(name)
	if err != nil {
		return nil, err
	}
	oldDir := s.env.Proj.Dir
	if err := project.CheckPathLength(filepath.Dir(oldDir), clean); err != nil {
		return nil, err
	}
	newDir := filepath.Join(filepath.Dir(oldDir), clean)
	if newDir != oldDir {
		if !sameDir(newDir, oldDir) {
			if _, err := os.Stat(newDir); err == nil {
				return nil, fmt.Errorf("同じ名前のフォルダ（%s）があります。別の名前にしてください", newDir)
			}
		}
		// The mark of the case is let go first: the folder cannot be
		// renamed while a file in it is held.
		s.env = nil
		s.held.Release()
		s.held = nil
		if err := os.Rename(oldDir, newDir); err != nil {
			if _, again := s.open(oldDir); again != nil {
				return nil, fmt.Errorf("フォルダの名前を変えられませんでした（%s）。案件も開き直せませんでした（%v）", renameWhy(err), again)
			}
			return nil, fmt.Errorf("フォルダの名前を変えられませんでした（%s）。案件のファイルを Excel やエクスプローラで開いていれば、閉じてからもう一度押してください", renameWhy(err))
		}
		s.drop(oldDir)
		s.edit = ops.EditCache{}
		if _, err := s.open(newDir); err != nil {
			return nil, fmt.Errorf("フォルダの名前は %s に変えましたが、開けませんでした（%v）", newDir, err)
		}
	}
	if err := s.env.SetCaseName(clean, s.now()); err != nil {
		return nil, err
	}
	s.remember(newDir, clean)
	return s.home(s.env)
}

// renameWhy tells why a folder could not be renamed, in a few words: the
// reason "a program has it open" is what the sentence after it says.
func renameWhy(err error) string {
	if fsx.InUse(err) {
		return "使用中"
	}
	return fsx.Why(err)
}
