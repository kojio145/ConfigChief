package ops

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/casefile"
	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/project"
	"github.com/kojio145/configchief/internal/sheet"
)

// The case written out to one file and read back (spec 14.9).

// CaseExport is a case written out.
type CaseExport struct {
	Data      []byte
	Name      string // the name of the file it is offered under
	Files     int    // files put in
	Encrypted bool
	NoSecrets bool
	// With the secrets taken out: how many values were found, how many
	// places of the texts were masked and in which files, and what could not
	// be masked.
	Values      int
	Masked      int
	MaskedFiles []string
	Left        []string
	Notes       []string
}

// Not written out (spec 14.9.1): what the case makes again, the copies of the
// book, the mark of the case in use.
func leftOut(rel string) bool {
	base := rel[strings.LastIndex(rel, "/")+1:]
	switch {
	case rel == "out" || strings.HasPrefix(rel, "out/"),
		rel == "state/backup" || strings.HasPrefix(rel, "state/backup/"),
		rel == project.LockFile,
		rel == LinkFile,
		strings.HasPrefix(base, "~$"),
		base == ".git":
		return true
	}
	return false
}

// textFile tells a file whose text can hold a secret and be masked.
func textFile(rel string) bool {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".xlsx", ".xls", ".xlsm", ".zip", ".png", ".jpg", ".jpeg", ".gif", ".pdf", ".exe", ".dll":
		return false
	}
	return true
}

// maskedPlace tells a file the secret values are replaced in wherever they
// stand: what a person put into the case (spec 14.30.1). The settings
// (project.yaml, packs/, rules/, mappings/, vars/, state/) are not: a
// secret that is a common word would break them.
func maskedPlace(rel string) bool {
	for _, dir := range []string{"input/", "extra/", "fill/"} {
		if strings.HasPrefix(rel, dir) {
			return true
		}
	}
	return false
}

// importedPlace tells a file of the folders the tool reads configurations
// from.
func importedPlace(rel string) bool {
	for _, dir := range []string{"input/old/", "input/new/", "input/logs/"} {
		if strings.HasPrefix(rel, dir) {
			return true
		}
	}
	return false
}

// SecretLeftError stops a case from being written out without its secrets:
// a value taken out is still in a file that was masked.
type SecretLeftError struct {
	Files []string // where, as shown to the user
}

func (e *SecretLeftError) Error() string {
	return "秘密の値が残るので、書き出していません（残っている所: " + strings.Join(e.Files, "、") + "）。「秘密の値を外す」を外し、パスワードを付けて書き出してください"
}

// ExportCase writes the open case out to one file (spec 14.9.1). password ""
// leaves it unsealed; noSecrets masks the secret values of the book and of
// the texts.
func (e *Env) ExportCase(noSecrets bool, password string, now time.Time) (*CaseExport, error) {
	root := e.Proj.Dir
	var rels []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." {
			return err
		}
		rel = filepath.ToSlash(rel)
		if leftOut(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil // a link may lead out of the case
		}
		if !d.IsDir() {
			rels = append(rels, rel)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("案件のフォルダを読めません（%s）", fsx.Why(err))
	}
	out := &CaseExport{Encrypted: password != "", NoSecrets: noSecrets}
	// The name of the book as project.yaml writes it and as the folder has
	// it may differ in case: Windows opens both as the same file.
	bookRel := filepath.ToSlash(e.Proj.Config.Book)
	isBook := func(rel string) bool { return strings.EqualFold(rel, bookRel) }
	var mask *secretSet
	var bookData []byte
	var bookRep *book.MaskReport
	var twice []string        // the sheets of the book that stand for a table another sheet has
	read := map[string]bool{} // the files whose secret columns were read
	if noSecrets {
		mask = &secretSet{byLine: map[string]map[int][]string{}}
		if data, err := os.ReadFile(e.Proj.BookPath()); err == nil {
			// The error of the book says the file and the reason already.
			masked, rep, err := book.MaskSecretsReport(data, filepath.Base(e.Proj.BookPath()), e.Schema, e.Proj.Config.Language)
			if err != nil {
				return nil, err
			}
			bookData, bookRep = masked, rep
			for _, v := range rep.Taken {
				mask.add(v, "", 0)
			}
			twice = sheetsLeftOut(data, filepath.Base(e.Proj.BookPath()), e)
		}
		left := e.collectSecrets(mask, read)
		out.Left = append(out.Left, left...)
		out.Values = len(mask.all)
	}
	var files []casefile.File
	var still []string // where a value taken out is still there
	for _, rel := range rels {
		if noSecrets && rel == "state/draft.yaml" {
			out.Notes = append(out.Notes, "保存していない下書きは入れていません（秘密の値が入っていることがあるため）")
			continue
		}
		var data []byte
		if noSecrets && isBook(rel) && bookData != nil {
			data = bookData
		} else {
			data, err = os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				return nil, fmt.Errorf("%s を読めません（%s）", rel, fsx.Why(err))
			}
		}
		switch {
		case !noSecrets:
		case isBook(rel):
			// The watch after the masking (spec 14.30.1): no value taken
			// out stays in a part of the book that no cell uses.
			parts, used, err := bookLeft(data, mask.all)
			if err != nil {
				return nil, fmt.Errorf("伏せたパラメータブックを確かめられません（%v）", err)
			}
			for _, p := range parts {
				still = append(still, rel+" の "+p)
			}
			out.Left = append(out.Left, bookNotMasked(rel, bookRep, twice, used)...)
		case !textFile(rel):
			// A book that is not the book of the case, a list of the
			// customer, a picture: wherever it is, its inside is as it was.
			if IsExcel(rel) || strings.EqualFold(filepath.Ext(rel), ".xlsm") {
				out.Left = append(out.Left, rel+"（Excel のファイルの中は伏せられません）")
			} else if maskedPlace(rel) || strings.HasPrefix(rel, "templates/") {
				out.Left = append(out.Left, rel+"（文字のファイルでないので、中は伏せられません）")
			}
		case maskedPlace(rel):
			if m, n := mask.apply(rel, data); n > 0 {
				data = m
				out.Masked += n
				out.MaskedFiles = append(out.MaskedFiles, rel)
			}
			if importedPlace(rel) && !read[rel] {
				out.Left = append(out.Left, rel+"（取り込めなかったファイルです。このファイルにだけある秘密の値は伏せられません）")
			}
			if mask.hits(data) > 0 {
				still = append(still, rel)
			}
		default:
			// A file of the settings: never replaced, only told.
			if n := mask.hits(data); n > 0 {
				out.Left = append(out.Left, fmt.Sprintf("%s（秘密の値と同じ文字が %d か所あります。設定のファイルなので伏せていません）", rel, n))
			}
		}
		files = append(files, casefile.File{Path: rel, Data: data})
	}
	if len(still) > 0 {
		return nil, &SecretLeftError{Files: still}
	}
	m := casefile.Manifest{Name: e.Proj.Config.Name, Written: now.Format(time.RFC3339), Version: e.Version, NoSecret: noSecrets}
	out.Data, err = casefile.Pack(m, files, password, now)
	if err != nil {
		return nil, err
	}
	out.Files = len(files)
	out.Name = CaseFileName(e.Proj.Config.Name, now)
	e.Proj.Log(now, "案件を書き出した（%d ファイル・暗号化 %v・秘密の値を外す %v）", out.Files, out.Encrypted, noSecrets)
	return out, nil
}

// placesShown is how many places of a book one line of CaseExport.Left names.
const placesShown = 10

// bookNotMasked tells what of the book written out without its secrets was
// not masked (spec 14.30.1): the cells of secret columns that hold a
// formula, the sheets that are not read, and the places where the letters of
// a value taken out still stand. None of them stops the export: the same
// letters in another cell are no secret by themselves, and a person looks
// at the places. used is the count of the watch (bookLeft), told when the
// book itself named no place.
func bookNotMasked(rel string, rep *book.MaskReport, twice []string, used int) []string {
	var out []string
	places := func(list []book.MaskPlace, all int) string {
		var names []string
		for i, p := range list {
			if i == placesShown {
				break
			}
			names = append(names, p.String())
		}
		text := strings.Join(names, "、")
		if rest := all - len(names); rest > 0 {
			text += fmt.Sprintf("、ほか %d か所", rest)
		}
		return text
	}
	if rep != nil {
		if n := len(rep.Formulas); n > 0 {
			out = append(out, fmt.Sprintf("%s（秘密の列に数式のセルが %d 個あります。数式は伏せられません: %s）", rel, n, places(rep.Formulas, n)))
		}
		for _, name := range rep.Unread {
			out = append(out, fmt.Sprintf("%s（シート「%s」は読めないシートです。中の秘密の値は伏せていません）", rel, name))
		}
	}
	for _, name := range twice {
		out = append(out, fmt.Sprintf("%s（シート「%s」は、同じ表のシートがほかにあるので読みません。中の秘密の値は伏せていません）", rel, name))
	}
	switch {
	case rep != nil && rep.LeftCount > 0:
		out = append(out, fmt.Sprintf("%s（秘密の値と同じ文字が %d か所に残っています。伏せていません: %s）", rel, rep.LeftCount, places(rep.Left, rep.LeftCount)))
	case used > 0:
		out = append(out, fmt.Sprintf("%s（秘密の列でないセルに、秘密の値と同じ文字が %d 種類あります。伏せていません）", rel, used))
	}
	return out
}

// sheetsLeftOut names the sheets of the book that are neither read as a
// table nor left alone as a sheet the tool does not know: a second sheet of
// a table another sheet has. Its secrets are not masked.
func sheetsLeftOut(data []byte, file string, e *Env) []string {
	bk, err := book.Read(data, file, e.Schema)
	if err != nil {
		return nil
	}
	src, err := sheet.Read(data)
	if err != nil {
		return nil
	}
	known := map[string]bool{}
	for _, info := range bk.Sheets {
		known[info.Name] = true
	}
	for _, n := range bk.Memo {
		known[n] = true
	}
	var out []string
	for _, s := range src.Sheets {
		if !known[s.Name] {
			out = append(out, s.Name)
		}
	}
	return out
}

// collectSecrets reads the configurations of input/old, input/new and
// input/logs and keeps the values of their secret columns, with the line
// each came from. read gets the files that were read. It gives what it could
// not look into: the files with unhandled lines (a secret there is not known
// as one). A file that was not imported at all (its vendor not told, left
// out for another file of the same host name, a fault of the import) is not
// in read: the caller tells it (spec 14.30.1).
func (e *Env) collectSecrets(mask *secretSet, read map[string]bool) (left []string) {
	tick := e.Tick
	e.Tick = nil
	defer func() { e.Tick = tick }()
	var sources []*Source
	for _, name := range []string{"old", "new"} {
		if s, err := e.Import(name, ""); err == nil {
			sources = append(sources, s)
		}
	}
	if s, _, err := e.importLogs(); err == nil {
		sources = append(sources, s)
	}
	for _, s := range sources {
		for _, f := range s.Files {
			if f.Result == nil {
				continue
			}
			read[f.Path] = true
			if n := f.Result.Count().Unknown; n > 0 {
				left = append(left, fmt.Sprintf("%s（読めなかった行 %d 行。その中の秘密の値は伏せられません）", f.Path, n))
			}
			addSecrets(mask, e, f.Result.Data)
		}
	}
	return left
}

func addSecrets(mask *secretSet, e *Env, ds *model.Dataset) {
	if ds == nil {
		return
	}
	for name, t := range ds.Tables {
		st := e.Schema.Table(name)
		if st == nil {
			continue
		}
		for _, r := range t.Rows {
			for col, c := range r.Cells {
				sc := st.Column(col)
				if sc == nil || !sc.Secret || c == nil {
					continue
				}
				for i, v := range c.Values {
					file, line := "", 0
					if i < len(c.Origins) {
						file, line = c.Origins[i].File, c.Origins[i].Line
					} else if len(c.Origins) > 0 {
						file, line = c.Origins[0].File, c.Origins[0].Line
					}
					mask.add(v, filepath.ToSlash(file), line)
				}
			}
		}
	}
}

// secretSet is the secret values to mask: the long ones wherever they are,
// the short ones (under minMask letters, too likely to be a word of
// something else) only on the line they were read from.
type secretSet struct {
	all    []string
	long   []string
	byLine map[string]map[int][]string // file → line → short values
	seen   map[string]bool
}

const minMask = 4

func (m *secretSet) add(v, file string, line int) {
	v = strings.TrimSpace(v)
	if v == "" || v == book.SecretMask {
		return
	}
	if m.seen == nil {
		m.seen = map[string]bool{}
	}
	if len([]rune(v)) >= minMask {
		if !m.seen[v] {
			m.seen[v] = true
			m.all = append(m.all, v)
			m.long = append(m.long, v)
		}
		return
	}
	if !m.seen[v] {
		m.seen[v] = true
		m.all = append(m.all, v)
	}
	if file == "" || line <= 0 {
		return
	}
	if m.byLine[file] == nil {
		m.byLine[file] = map[int][]string{}
	}
	m.byLine[file][line] = append(m.byLine[file][line], v)
}

// hits counts the places of a text that hold a long value.
func (m *secretSet) hits(data []byte) int {
	text := string(data)
	n := 0
	for _, v := range m.long {
		n += strings.Count(text, v)
	}
	return n
}

// apply masks the values in the text of a file and gives how many places.
func (m *secretSet) apply(rel string, data []byte) ([]byte, int) {
	if len(m.long) == 0 && len(m.byLine[rel]) == 0 {
		return data, 0
	}
	text := string(data)
	n := 0
	long := append([]string{}, m.long...)
	sort.SliceStable(long, func(i, j int) bool { return len(long[i]) > len(long[j]) })
	for _, v := range long {
		if c := strings.Count(text, v); c > 0 {
			n += c
			text = strings.ReplaceAll(text, v, book.SecretMask)
		}
	}
	if short := m.byLine[rel]; len(short) > 0 {
		lines := strings.SplitAfter(text, "\n")
		nos := make([]int, 0, len(short))
		for no := range short {
			nos = append(nos, no)
		}
		sort.Ints(nos)
		for _, no := range nos {
			if no-1 >= len(lines) {
				continue
			}
			for _, v := range short[no] {
				re := regexp.MustCompile(`(^|[\s"'])` + regexp.QuoteMeta(v) + `($|[\s"'\r\n])`)
				l := lines[no-1]
				if re.MatchString(l) {
					n += len(re.FindAllStringIndex(l, -1))
					lines[no-1] = re.ReplaceAllString(l, "${1}"+book.SecretMask+"${2}")
				}
			}
		}
		text = strings.Join(lines, "")
	}
	return []byte(text), n
}

// CaseFileName is the name the file of a case written out at now is offered
// under.
func CaseFileName(name string, now time.Time) string {
	return SafeFileName(name, "case") + "_" + project.Stamp(now) + ".ccase"
}

// SafeFileName keeps a name to what a Windows file name may hold (def when
// nothing is left).
func SafeFileName(name, def string) string {
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	name = strings.TrimRight(name, ". ")
	if name == "" {
		return def
	}
	return name
}

// CaseImport is a case read back from its file.
type CaseImport struct {
	Dir       string // the case folder made
	Name      string
	Files     int
	NoSecrets bool   // its secrets were taken out when it was written
	Written   string // when it was written
	Version   string // the ConfigChief that wrote it
}

// halfDone begins the name of the folder a case file is spread into before
// it takes its name.
const halfDone = ".ccase-"

// halfDoneAge is how old such a folder is before it is taken for one left
// behind (a window that is spreading a case right now keeps its own).
const halfDoneAge = 10 * time.Minute

// clearHalfDone takes away the folders a spreading that ended halfway (the
// program was closed, the PC went down) left under parent. What cannot be
// taken away stays: the list of the cases does not show it.
func clearHalfDone(parent string) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	for _, ent := range entries {
		if !ent.IsDir() || !strings.HasPrefix(ent.Name(), halfDone) {
			continue
		}
		if info, err := ent.Info(); err == nil && time.Since(info.ModTime()) > halfDoneAge {
			os.RemoveAll(filepath.Join(parent, ent.Name()))
		}
	}
}

// ImportCase spreads the file of a case under parent, in a new folder named
// after the case (spec 14.9.2). A folder that is there is never written into.
// The files go to a folder with a temporary name first (its name begins with
// "." so that the list of the cases does not show it) and the folder takes
// its name when all of them are written; a failure takes the temporary
// folder away (spec 14.30.4).
func ImportCase(data []byte, password, parent string) (*CaseImport, error) {
	m, files, err := casefile.Unpack(data, password)
	if err != nil {
		return nil, err
	}
	has := false
	for _, f := range files {
		has = has || f.Path == project.ConfigFile
	}
	if !has {
		return nil, errors.New("案件のファイルではありません（中に project.yaml がありません）")
	}
	if st, err := os.Stat(parent); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("広げる場所のフォルダがありません: %s", parent)
	}
	// The same limit as for a new case and a new name (spec 14.30.5,
	// 14.31.7): the delivery set of the case must fit in a path of Windows.
	// Nothing is made when it does not.
	base := SafeFileName(m.Name, "case")
	if abs, err := filepath.Abs(parent); err == nil && project.CheckPathLength(abs, longer(base, m.Name)) != nil {
		return nil, fmt.Errorf("案件「%s」をこの場所に広げると、納品一式のファイルのパスが Windows の上限を超えます。浅いフォルダ（パスの短い場所）に広げてください: %s", m.Name, abs)
	}
	clearHalfDone(parent)
	tmp, err := os.MkdirTemp(parent, halfDone+"*")
	if err != nil {
		return nil, fmt.Errorf("フォルダを作れません（%s）", fsx.Why(err))
	}
	done := false
	defer func() {
		if !done {
			os.RemoveAll(tmp)
		}
	}()
	for _, f := range files {
		p := filepath.Join(tmp, filepath.FromSlash(f.Path))
		if rel, err := filepath.Rel(tmp, p); err != nil || strings.HasPrefix(rel, "..") {
			return nil, fmt.Errorf("ファイルの名前 %q は使えません", f.Path)
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, fmt.Errorf("%s を書けません（%s）", f.Path, fsx.Why(err))
		}
		if err := os.WriteFile(p, f.Data, 0o644); err != nil {
			return nil, fmt.Errorf("%s を書けません（%s）", f.Path, fsx.Why(err))
		}
	}
	dir := filepath.Join(parent, base)
	for i := 2; ; i++ {
		if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
			// A folder made by someone else in this instant makes the
			// rename fail: the next name is tried.
			if err := os.Rename(tmp, dir); err == nil {
				break
			} else if _, serr := os.Lstat(dir); serr != nil {
				return nil, fmt.Errorf("フォルダを作れません（%s）", fsx.Why(err))
			}
		}
		if i > 999 {
			return nil, fmt.Errorf("%s に同じ名前のフォルダが多すぎます", parent)
		}
		dir = filepath.Join(parent, fmt.Sprintf("%s_%d", base, i))
	}
	done = true
	return &CaseImport{Dir: dir, Name: m.Name, Files: len(files), NoSecrets: m.NoSecret, Written: m.Written, Version: m.Version}, nil
}

// longer gives the one of two names that takes more room in a path of
// Windows.
func longer(a, b string) string {
	if len(utf16.Encode([]rune(b))) > len(utf16.Encode([]rune(a))) {
		return b
	}
	return a
}
