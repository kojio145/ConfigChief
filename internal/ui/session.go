// Package ui makes what the screens show: it calls the steps of package ops
// and turns their outcomes into plain values the page can draw. It knows
// nothing of the window; the entry point of the tool binds a Session to it.
//
// A screen masks the secrets whatever the case says (spec 14).
//
// Spec: spec 14, 14.1.
package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/ops"
	"github.com/kojio145/configchief/internal/project"
)

// maxRecent is how many cases the list of recent cases keeps (spec 14.1).
const maxRecent = 10

// Session is what one window works on: the open case and the last outcomes.
type Session struct {
	// Progress, if set, is told before each file of an import and before each
	// device of a generation how many are done.
	Progress func(done, total int, file string)

	version  string
	settings string // the file of the settings ("" = none is kept)
	now      func() time.Time

	// base is the place of the cases by default (spec 14.15.1: projects
	// next to the exe); place is the one the user chose instead ("" = base).
	base  string
	place string

	mu      sync.Mutex
	recent  []Recent
	name    string              // the name the last approval was given with
	grid    map[string]GridPref // how the table of each sheet is seen (spec 14.6)
	edit    ops.EditCache       // the sheets of the book the table read last
	env     *ops.Env
	imports map[string]*ops.ImportOutcome // the last import of "old" and of "new"
	shown   *ops.GenerateOutcome          // the result the screen shows (nil = none)
	// mig: the findings of a migration each screen showed last, by the name
	// of the screen (migMapping and the like; spec 14.30.2). A screen
	// approves from its own list, whatever the others showed since.
	mig   map[string]*ops.Verdicts
	tree  *ops.TreeOutcome // the comparison of every device the screen showed last (nil = none)
	cc    *ccShown         // the check of new configurations the screen showed last (nil = none)
	wrote written          // what the last generation or check wrote
	// draft tells that shown is a check over the draft of the table (spec
	// 14.12.3): nothing is approved on it. kept is what wrote was before.
	draft bool
	kept  written
	stop  atomic.Bool
	quit  atomic.Bool // the window is closing: no step begins any more
	zoom  int         // the zoom of the page in per cent (0 = 100; spec 14.8.6)
	opens openCache   // the count of the unhandled lines (spec 14.12.1)

	// held is the mark of the open case (spec 14.8.2; nil = none could be
	// made); newer is the version of a newer ConfigChief that used the case
	// ("" = this one may write it; spec 14.8.3).
	held  *project.Held
	newer string
}

// SettingsFile gives the place of the settings of the user: the recent cases
// and the name for the approvals ("" if the system names no such place).
func SettingsFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "ConfigChief", "settings.json")
}

// New starts a session. settings is the file that keeps the recent cases
// ("" = keep none).
func New(version, settings string) *Session {
	s := &Session{version: version, settings: settings, now: time.Now, imports: map[string]*ops.ImportOutcome{}, base: DefaultPlace()}
	s.load()
	return s
}

// Recent is a case that was open before.
type Recent struct {
	Dir     string `json:"dir"`
	Name    string `json:"name"`
	Missing bool   `json:"missing"` // the folder is not a case folder any more
	// Err: why the case cannot be opened, as the list shows it ("" = it
	// can; spec 14.30.4).
	Err string `json:"err"`
	// For the list of the cases (spec 14.30.5): the kind of the case in
	// words and the day its book (or, without one, its settings) was last
	// written. "" where the list does not tell them.
	Kind  string `json:"kind,omitempty"`
	Wrote string `json:"wrote,omitempty"`
	// Step: the step the case stood at when its steps were last told on a
	// screen, as the menu shows it ("2-1. 新旧対照表（機器）"; "" = not kept
	// yet). One line read from the case; nothing is counted (spec 14.31.7).
	Step string `json:"step,omitempty"`
}

type settingsFile struct {
	Recent []Recent `json:"recent"`
	Name   string   `json:"name,omitempty"` // who approves (spec 11.4, 14.2)
	// Grid: sheet → the hidden columns and the widths of the table over the
	// book (spec 14.6).
	Grid map[string]GridPref `json:"grid,omitempty"`
	// Zoom: the zoom of the page in per cent (spec 14.8.6; 0 = 100).
	Zoom int `json:"zoom,omitempty"`
	// Place: where the cases are made, if not next to the exe (spec
	// 14.15.1).
	Place string `json:"place,omitempty"`
}

// readSettings reads the file of the settings (false = there is none that
// can be read; a broken file is as good as none: it is written anew).
func readSettings(path string) (settingsFile, bool) {
	var f settingsFile
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &f) != nil {
		return settingsFile{}, false
	}
	return f, true
}

func (s *Session) load() {
	if s.settings == "" {
		return
	}
	if f, ok := readSettings(s.settings); ok {
		s.adopt(f)
		s.zoom = cleanZoom(f.Zoom)
	}
}

// adopt takes the settings of a file as those of the session, but the zoom:
// the zoom of a window is its own until it is changed in it.
func (s *Session) adopt(f settingsFile) {
	s.name = strings.TrimSpace(f.Name)
	s.place = strings.TrimSpace(f.Place)
	s.grid = map[string]GridPref{}
	for k, p := range f.Grid {
		if p = p.clean(); k != "" && len(p.Hidden)+len(p.Widths) > 0 {
			s.grid[k] = p
		}
	}
	s.recent = nil
	for _, r := range f.Recent {
		if r.Dir != "" && len(s.recent) < maxRecent {
			s.recent = append(s.recent, Recent{Dir: r.Dir, Name: r.Name})
		}
	}
}

// update changes the settings and writes them. The file is read anew right
// before, and only what change touches is put into it: what another window
// wrote meanwhile (the place, the recent cases, the widths, the name) stays
// (spec 14.30.4). The file is written whole or not at all. Settings that
// cannot be written do not stop the work.
func (s *Session) update(change func(f *settingsFile)) {
	f := settingsFile{Name: s.name, Grid: s.grid, Zoom: s.zoom, Place: s.place}
	for _, r := range s.recent {
		f.Recent = append(f.Recent, Recent{Dir: r.Dir, Name: r.Name})
	}
	if s.settings != "" {
		if g, ok := readSettings(s.settings); ok {
			f = g
		}
	}
	if f.Grid == nil {
		f.Grid = map[string]GridPref{}
	}
	change(&f)
	s.adopt(f)
	if s.settings == "" {
		return
	}
	out := settingsFile{Recent: []Recent{}, Name: s.name, Grid: s.grid, Zoom: cleanZoom(f.Zoom), Place: s.place}
	out.Recent = append(out.Recent, s.recent...)
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(s.settings), 0o755) != nil {
		return
	}
	fsx.WriteAtomic(s.settings, append(data, '\n'), 0o644)
}

// setName keeps the name the approvals and the judgments are given with.
func (s *Session) setName(name string) {
	s.update(func(f *settingsFile) { f.Name = name })
}

// remember puts a case at the top of the recent ones.
func (s *Session) remember(dir, name string) {
	s.update(func(f *settingsFile) {
		list := []Recent{{Dir: dir, Name: name}}
		for _, r := range f.Recent {
			if r.Dir != "" && !sameDir(r.Dir, dir) && len(list) < maxRecent {
				list = append(list, Recent{Dir: r.Dir, Name: r.Name})
			}
		}
		f.Recent = list
	})
}

// drop takes a case off the recent ones.
func (s *Session) drop(dir string) {
	s.update(func(f *settingsFile) {
		var list []Recent
		for _, r := range f.Recent {
			if !sameDir(r.Dir, dir) {
				list = append(list, r)
			}
		}
		f.Recent = list
	})
}

func sameDir(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// Case names the open case.
type Case struct {
	Dir  string `json:"dir"`
	Name string `json:"name"`
	Kind string `json:"kind"` // "更改" | "新規"
	Book string `json:"book"` // the file name of the parameter book
}

// State is what the page needs to draw its frame.
type State struct {
	Version string   `json:"version"`
	Case    *Case    `json:"case"` // nil = no case is open
	Recent  []Recent `json:"recent"`
	// ReadOnly says why the open case is only read ("" = it is not; spec
	// 14.8.3).
	ReadOnly string `json:"readOnly"`
	Zoom     int    `json:"zoom"` // per cent
}

// State tells which case is open and which were open before.
func (s *Session) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state()
}

func (s *Session) state() State {
	st := State{Version: s.version, Recent: []Recent{}, Zoom: s.zoom}
	if st.Zoom == 0 {
		st.Zoom = 100
	}
	if s.env != nil {
		st.Case = caseOf(s.env)
		if s.newer != "" {
			st.ReadOnly = (&project.ReadOnlyError{Newer: s.newer, Mine: s.version}).Error()
		}
	}
	place := s.placeDir()
	for _, r := range s.recent {
		if place != "" && sameDir(filepath.Dir(r.Dir), place) {
			continue // the list of the place has it (spec 14.15.1)
		}
		// A case on the network is not looked at here: a place that does
		// not answer would hold the start and the list (opening it tells).
		if !networkPlace(r.Dir) {
			if _, err := os.Stat(filepath.Join(r.Dir, project.ConfigFile)); err != nil {
				r.Missing = true
			} else if _, err := project.Open(r.Dir); err != nil {
				r.Err = s.cannotOpen(r.Dir, err)
			}
		}
		st.Recent = append(st.Recent, r)
	}
	return st
}

// networkPlace tells a folder on the network (a UNC path or a network
// drive): looking into it may wait long when it does not answer. (A
// variable: the tests have no such place.)
var networkPlace = func(dir string) bool {
	return strings.HasPrefix(project.SharedPlace(dir), "ネットワーク")
}

// newerCase is what a case with settings of a newer ConfigChief says.
const newerCase = "この案件は新しい版で使われています。最新版にしてください"

// openError gives the error of opening a case as the screen tells it: a
// project.yaml with settings this version does not know, in a case a newer
// version used, asks for the newest version (spec 14.30.4).
func (s *Session) openError(err error) error {
	var unknown *project.UnknownSettingError
	if errors.As(err, &unknown) && unknown.Tool != "" && project.VersionNewer(unknown.Tool, s.version) {
		return errors.New(newerCase)
	}
	return err
}

// cannotOpen is the line of the list of the cases for a case that cannot be
// opened: the reason in one line, the files named from the case folder.
func (s *Session) cannotOpen(dir string, err error) string {
	why := s.openError(err).Error()
	why = strings.ReplaceAll(why, dir+string(filepath.Separator), "")
	return "開けません: " + strings.Join(strings.Fields(why), " ")
}

func caseOf(e *ops.Env) *Case {
	c := e.Proj.Config
	kind := "更改"
	if c.Kind == "new" {
		kind = "新規"
	}
	return &Case{Dir: e.Proj.Dir, Name: c.Name, Kind: kind, Book: c.Book}
}

// Create makes a case folder in dir and opens it. kind is "migration" or
// "new"; an empty name takes the name of the folder.
func (s *Session) Create(dir, name, kind string) (*Home, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := cleanDir(dir)
	if err != nil {
		return nil, err
	}
	if _, err := project.Init(dir, strings.TrimSpace(name), kind); err != nil {
		return nil, err
	}
	return s.open(dir)
}

// Open opens a case folder.
func (s *Session) Open(dir string) (*Home, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := cleanDir(dir)
	if err != nil {
		return nil, err
	}
	return s.open(dir)
}

func cleanDir(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", errors.New("フォルダを選んでください")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("%s を開けません（%s）", dir, fsx.Why(err))
	}
	return abs, nil
}

func (s *Session) open(dir string) (*Home, error) {
	// The mark of the case first (spec 14.8.2): a case open elsewhere is not
	// read at all. The case this window has open keeps its mark.
	var held *project.Held
	same := s.env != nil && sameDir(s.env.Proj.Dir, dir)
	if !same && lockCases {
		h, err := project.Lock(dir)
		if err != nil {
			return nil, err
		}
		held = h
	}
	e, err := ops.Open(dir)
	if err != nil {
		// Nothing was made in a folder that is no case: Lock gives no mark
		// for it (spec 14.30.4).
		held.Release()
		return nil, s.openError(err)
	}
	if !same {
		s.held.Release()
		s.held = held
	}
	s.newer = project.NoteTool(dir, s.version)
	s.use(e)
	s.forget()
	s.remember(dir, e.Proj.Config.Name)
	return s.home(e)
}

// forget drops the outcomes of the case that was open before.
func (s *Session) forget() {
	s.imports = map[string]*ops.ImportOutcome{}
	s.mig, s.tree, s.cc = map[string]*ops.Verdicts{}, nil, nil
	s.shown, s.wrote, s.draft, s.kept = nil, written{}, false, written{}
}

func (s *Session) use(e *ops.Env) {
	e.Version = s.version
	e.Proj.ReadOnly = s.newer != "" // spec 14.8.3: the steps write nothing but under out/
	e.Tick = s.tick
	e.Edit = &s.edit
	s.env = e
}

// Close closes the case; the page shows the list of cases again.
func (s *Session) Close() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.env = nil
	s.held.Release()
	s.held, s.newer = nil, ""
	s.forget()
	return s.state()
}

// Forget takes a case off the list of recent ones. The folder stays.
func (s *Session) Forget(dir string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drop(dir)
	return s.state()
}

// errNoCase is what a step says when no case is open.
var errNoCase = errors.New("案件を開いていません。「案件一覧」で案件を開いてください")

// errGone is what an approval says of a finding the list of the screen does
// not have any more.
var errGone = errors.New("その指摘は、今の一覧にありません。チェックし直すか、画面を開き直してください")

// errOneDevice is what an approval for "its device" says of a finding of no
// one device.
var errOneDevice = errors.New("機器を 1 台に決められない指摘です。範囲を「この指摘だけ」にしてください")

// errStopped is what a step gives when the user stopped it.
var errStopped = errors.New("止めました。途中までの結果は書いていません")

// Cancel stops the step that is running, before its next file or device. The
// step then writes nothing (spec 14).
func (s *Session) Cancel() { s.stop.Store(true) }

// Shutdown is what the window does when it is closed (spec 14.30.5): the
// step that is running is stopped before its next file or device and writes
// nothing, no step that waited behind it begins, and the case is let go, so
// that the tool can be started and the case opened again at once. It comes
// back when the step has stopped.
func (s *Session) Shutdown() {
	s.quit.Store(true)
	s.Cancel()
	s.Close()
}

func (s *Session) tick(done, total int, file string) error {
	if s.stop.Load() {
		return errStopped
	}
	if s.Progress != nil {
		s.Progress(done, total, file)
	}
	return nil
}

// begin starts a step on the open case. The case is read anew each time:
// what the user changed in project.yaml or under packs/ since counts, as it
// does on the command line.
func (s *Session) begin() (*ops.Env, error) {
	if s.env == nil {
		return nil, errNoCase
	}
	if s.quit.Load() {
		// A step that waited behind the one that was stopped.
		return nil, errStopped
	}
	e, err := ops.Open(s.env.Proj.Dir)
	if err != nil {
		return nil, s.openError(err)
	}
	s.use(e)
	s.stop.Store(false)
	return e, nil
}

// lockCases: a case is held while it is open (spec 14.8.2). The tests of the
// package open one case from several sessions and turn it off.
var lockCases = true

// beginWrite is begin for a step that writes the case: a case used by a
// newer ConfigChief is only read (spec 14.8.3).
func (s *Session) beginWrite() (*ops.Env, error) {
	if s.env != nil && s.newer != "" {
		return nil, &project.ReadOnlyError{Newer: s.newer, Mine: s.version}
	}
	return s.begin()
}

// ReadOnly tells whether the open case is only read.
func (s *Session) readOnly() bool { return s.env != nil && s.newer != "" }

// cleanZoom keeps the zoom between 70 and 150 per cent, in steps of 10 (0 =
// 100, nothing chosen).
func cleanZoom(z int) int {
	if z == 0 {
		return 0
	}
	z = (z + 5) / 10 * 10
	if z < 70 {
		z = 70
	}
	if z > 150 {
		z = 150
	}
	if z == 100 {
		return 0
	}
	return z
}

// SetZoom keeps the zoom of the page (spec 14.8.6) and gives it as kept.
func (s *Session) SetZoom(z int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.zoom = cleanZoom(z)
	s.update(func(f *settingsFile) { f.Zoom = s.zoom })
	if s.zoom == 0 {
		return 100
	}
	return s.zoom
}

// PackInfo names a vendor pack that can be used.
type PackInfo struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Title   string `json:"title"` // the name of the pack, for a person (spec 14.18.2)
}

func packInfo(e *ops.Env, id string) PackInfo {
	p := e.Packs[id]
	t := p.Title["ja"]
	return PackInfo{ID: id, Version: p.Version, Title: t}
}

// Home is the first screen of a case (spec 14.1).
type Home struct {
	Case     Case       `json:"case"`
	Old      int        `json:"old"`      // files in input/old
	New      int        `json:"new"`      // files in input/new
	HasBook  bool       `json:"hasBook"`  // the parameter book is there
	BookTime string     `json:"bookTime"` // when it was written last
	LastOut  string     `json:"lastOut"`  // the newest folder under out/ ("" = none)
	LastGen  string     `json:"lastGen"`  // when the configurations were generated last ("" = never)
	Packs    []PackInfo `json:"packs"`
	// Problems: the packs of the case folder that are not used, and the
	// state files that are there and hold nothing (spec 14.31.7).
	Problems []string `json:"problems"`
	// Draft is the number of changes made in the tables of the screen that
	// are not in the parameter book yet (spec 14.6).
	Draft int `json:"draft"`
	// Shared says the case is on a shared place ("" = it is not; spec
	// 14.8.13).
	Shared string `json:"shared"`
	// DeliveryNames is the language of the names of the delivery set: "ja"
	// | "en" (spec 14.15.4).
	DeliveryNames string `json:"deliveryNames"`
}

// Home tells where the case stands.
func (s *Session) Home() (*Home, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.begin()
	if err != nil {
		return nil, err
	}
	return s.home(e)
}

func (s *Session) home(e *ops.Env) (*Home, error) {
	h := &Home{Case: *caseOf(e), Packs: []PackInfo{}, Problems: strs(append(append([]string{}, e.PackProblems...), e.StateNotes...)), LastGen: e.LastGeneration(), Draft: e.DraftCount()}
	old, err := e.Proj.Inputs("old")
	if err != nil {
		return nil, err
	}
	nw, err := e.Proj.Inputs("new")
	if err != nil {
		return nil, err
	}
	h.Old, h.New = len(old), len(nw)
	h.DeliveryNames = "ja"
	if e.Proj.Config.Export.DeliveryNames == "en" {
		h.DeliveryNames = "en"
	}
	if why := project.SharedPlace(e.Proj.Dir); why != "" {
		h.Shared = fmt.Sprintf(project.SharedNote, why)
	}
	if info, err := os.Stat(e.Proj.BookPath()); err == nil {
		h.HasBook = true
		h.BookTime = info.ModTime().Format("2006-01-02 15:04")
	}
	if entries, err := os.ReadDir(e.Proj.Path("out")); err == nil {
		var dirs []string
		for _, ent := range entries {
			if ent.IsDir() {
				dirs = append(dirs, ent.Name())
			}
		}
		sort.Strings(dirs)
		if len(dirs) > 0 {
			h.LastOut = "out/" + dirs[len(dirs)-1]
		}
	}
	for _, id := range e.PackIDs {
		h.Packs = append(h.Packs, packInfo(e, id))
	}
	return h, nil
}

// Path gives the place of a file or a folder of the case folder, for opening
// it with the program of the system. rel is written with "/" ("" = the case
// folder itself). Nothing outside the case folder is given, and of the files
// only what the tool writes for a person to read: a book or a report.
func (s *Session) Path(rel string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil {
		return "", errNoCase
	}
	if strings.ContainsAny(rel, `\:`) || strings.HasPrefix(rel, "/") {
		return "", fmt.Errorf("%s は開けません（案件フォルダの中の場所ではありません）", rel)
	}
	for _, part := range strings.Split(rel, "/") {
		if part == ".." {
			return "", fmt.Errorf("%s は開けません（案件フォルダの中の場所ではありません）", rel)
		}
	}
	path := s.env.Proj.Path(rel)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) && caseFolder(rel) && !s.readOnly() {
		// A folder of the case is made when it is first used (spec
		// 14.15.5): opening it is a use.
		if err := os.MkdirAll(path, 0o755); err != nil {
			return "", fmt.Errorf("%s を作れません（%s）", rel, fsx.Why(err))
		}
		info, err = os.Stat(path)
	}
	if err != nil {
		return "", fmt.Errorf("%s は、まだありません", rel)
	}
	if ext := strings.ToLower(filepath.Ext(path)); !info.IsDir() && ext != ".xlsx" && ext != ".html" {
		return "", fmt.Errorf("%s は開けません（開けるのはフォルダと .xlsx、.html だけです）", rel)
	}
	return path, nil
}

// strs gives a list that is never nil: the page gets [] and not null.
func strs(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// caseFolder tells whether rel is one of the folders a case may have.
func caseFolder(rel string) bool {
	for _, f := range project.Folders {
		if rel == f {
			return true
		}
	}
	return false
}
