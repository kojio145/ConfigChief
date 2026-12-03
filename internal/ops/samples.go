package ops

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/fill"
	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/importer"
	"github.com/kojio145/configchief/internal/listimport"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/project"
	"github.com/kojio145/configchief/internal/render"
)

// The samples a new configuration is matched with (appendix C 4.6).
//
// Owner: m33-samples.

const samplesDir = "samples"

// SampleTarget is one new configuration to match with the samples.
type SampleTarget struct {
	Host  string
	Pack  string
	Group string // the groups of the device in the book, joined with "," ("" if none)
	Path  string // input/new/…
	Text  string // the text of the file as read
}

// SampleOutcome is what matching the samples found.
type SampleOutcome struct {
	// Findings are N-906 and N-907; a sample that is wrongly written gives
	// one N-906 error of the case as a whole (Firm, not approvable by
	// severity change).
	Findings []check.Finding
	Missing  []MissingLine
	// Looked gives, by host, the samples that were put on it.
	Looked map[string][]string
	// Skipped gives, by host, why a sample that is for it could not be put
	// on (a value it needs is empty, ...).
	Skipped map[string]string
	Inputs  []InputFile
	Notes   []string
}

// sampleNames lists the samples of samples/ by name: the files ending in
// ".txt", not those whose name starts with "." or "~$".
func (e *Env) sampleNames() ([]string, error) {
	entries, err := os.ReadDir(e.Proj.Path(samplesDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s を読めません（%s）", samplesDir, fsx.Why(err))
	}
	var out []string
	for _, ent := range entries {
		n := ent.Name()
		if ent.IsDir() || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "~$") || !strings.EqualFold(path.Ext(n), ".txt") {
			continue
		}
		out = append(out, n)
	}
	sort.Strings(out)
	return out, nil
}

// HasSamples tells whether samples/ holds a sample.
func (e *Env) HasSamples() bool {
	names, err := e.sampleNames()
	return err == nil && len(names) > 0
}

// sampleFor tells whether a sample is for a device, by the sample's file
// name: _all (every device), the ID of the device's pack, @ and the device's
// group in the book, or the device's host name.
func sampleFor(file string, t SampleTarget) bool {
	base := strings.TrimSuffix(file, path.Ext(file))
	switch {
	case strings.EqualFold(base, "_all"):
		return true
	case strings.HasPrefix(base, "@"):
		for _, g := range strings.Split(t.Group, ",") {
			if g = strings.TrimSpace(g); g != "" && strings.EqualFold(strings.TrimSpace(base[1:]), g) {
				return true
			}
		}
		return false
	case t.Pack != "" && strings.EqualFold(base, t.Pack):
		return true
	}
	k := listimport.DeviceKey(base)
	return k != "" && k == listimport.DeviceKey(t.Host)
}

// sampleFile is one sample of samples/ as it was read.
type sampleFile struct {
	file string // the file name
	b    *fill.Bound
	// fault tells why the sample cannot be used ("" if it can).
	fault string
}

// matchSamples matches each target with the samples that are for it. bk is
// the parameter book of the case (nil if there is none).
func (e *Env) matchSamples(targets []SampleTarget, bk *book.Book) (*SampleOutcome, error) {
	o := &SampleOutcome{Looked: map[string][]string{}, Skipped: map[string]string{}}
	names, err := e.sampleNames()
	if err != nil || len(names) == 0 {
		return o, err
	}
	src, ruleOf, varsFault := e.sampleSources(targets, bk, o)
	var samples []*sampleFile
	usedInputs := map[string]string{}
	for _, name := range names {
		rel := samplesDir + "/" + name
		s := &sampleFile{file: name}
		samples = append(samples, s)
		data, err := os.ReadFile(e.Proj.Path(rel))
		if err != nil {
			s.fault = fmt.Sprintf("読めません（%s）", fsx.Why(err))
			continue
		}
		usedInputs[rel] = sha(data)
		text, err := project.ReadText(e.Proj.Path(rel))
		if err != nil {
			s.fault = err.Error()
			continue
		}
		tp, err := fill.ParseSample(strings.TrimSuffix(name, path.Ext(name)), text)
		if err != nil {
			s.fault = err.Error()
			continue
		}
		b, errs := fill.Bind(tp, src)
		if len(errs) > 0 {
			var msgs []string
			for _, err := range errs {
				msgs = append(msgs, err.Error())
			}
			if varsFault != "" {
				msgs = append(msgs, varsFault)
			}
			s.fault = strings.Join(msgs, "／")
			continue
		}
		for _, l := range b.Lists {
			r := ruleOf[l.Name]
			if r.err != nil {
				s.fault = fmt.Sprintf("変数ルール「%s」の一覧を読めません（%s）", l.Name, fsx.Why(r.err))
				break
			}
			for _, p := range []string{r.path, r.list} {
				if p == "" || usedInputs[p] != "" {
					continue
				}
				if data, err := os.ReadFile(e.Proj.Path(p)); err == nil {
					usedInputs[p] = sha(data)
				}
			}
		}
		if s.fault == "" {
			s.b = b
		}
	}
	// A sample that cannot be used is one error of the case as a whole.
	for _, s := range samples {
		if s.fault == "" {
			continue
		}
		f := check.New("N-906", check.Error, "", model.Ref{}, fmt.Sprintf("見本 %s/%s を使えません（書き方の誤り）: %s", samplesDir, s.file, s.fault), model.KV{Name: "見本", Value: s.file})
		f.Firm = true
		o.Findings = append(o.Findings, f)
	}
	for _, s := range samples {
		hit := false
		for _, t := range targets {
			if sampleFor(s.file, t) {
				hit = true
				break
			}
		}
		if !hit {
			o.Notes = append(o.Notes, fmt.Sprintf("見本 %s/%s は、どの機器にも当たりませんでした（ファイル名で当てる機器を決めます: _all・パックの ID・@グループ・ホスト名）", samplesDir, s.file))
		}
	}
	for _, t := range targets {
		e.matchTarget(t, samples, src, o)
	}
	for p, h := range usedInputs {
		o.Inputs = append(o.Inputs, InputFile{Path: p, SHA256: h})
	}
	sort.Slice(o.Inputs, func(i, j int) bool { return o.Inputs[i].Path < o.Inputs[j].Path })
	return o, nil
}

// sampleRule is a variable rule the samples may use: its file, its list
// file and why its list could not be read.
type sampleRule struct {
	path, list string
	err        error
}

// sampleSources reads what the names of the samples are looked up in: the
// variable rules with their lists, and the book. varsFault tells that the
// variable rules have faults (none of them is read then).
func (e *Env) sampleSources(targets []SampleTarget, bk *book.Book, o *SampleOutcome) (src *fill.Sources, rules map[string]sampleRule, varsFault string) {
	src = &fill.Sources{}
	rules = map[string]sampleRule{}
	var known []string
	for _, t := range targets {
		known = append(known, t.Host)
	}
	if bk != nil {
		ds, problems := bk.Expand(e.Schema)
		for _, p := range problems {
			o.Notes = append(o.Notes, "ブックの注意: "+p.String())
		}
		fb := &fillBook{sc: e.Schema, of: render.ByDevice(e.Schema, ds), hosts: book.Hosts(ds), keys: map[string]string{}}
		for _, h := range fb.hosts {
			fb.keys[listimport.DeviceKey(h)] = h
		}
		src.Book = fb
		known = append(known, fb.hosts...)
	}
	vr, err := e.varRules()
	if err != nil {
		return src, rules, err.Error()
	}
	for _, r := range vr {
		l, file, _, err := e.fillList(r, known)
		src.Lists = append(src.Lists, l)
		rules[l.Name] = sampleRule{path: r.Path, list: file, err: err}
	}
	return src, rules, ""
}

// matchTarget matches one new configuration with the samples for it.
func (e *Env) matchTarget(t SampleTarget, samples []*sampleFile, src *fill.Sources, o *SampleOutcome) {
	skip := func(file, why string) {
		msg := fmt.Sprintf("見本 %s: %s", file, why)
		if prev := o.Skipped[t.Host]; prev != "" {
			msg = prev + "／" + msg
		}
		o.Skipped[t.Host] = msg
	}
	p := e.Packs[t.Pack]
	var cfgSecrets []string
	cfgRead := false
	seen := map[string]bool{}
	for _, s := range samples {
		if !sampleFor(s.file, t) {
			continue
		}
		if s.b == nil {
			skip(s.file, "書き方に誤りがあるため、使いませんでした")
			continue
		}
		if p == nil {
			skip(s.file, "メーカーを判定できないため、照合できません")
			continue
		}
		out, err := s.b.Fill(t.Host)
		if err != nil {
			skip(s.file, err.Error())
			continue
		}
		diff, err := fill.MatchSample(out, t.Text, p)
		if err != nil {
			skip(s.file, err.Error())
			continue
		}
		o.Looked[t.Host] = append(o.Looked[t.Host], s.file)
		secrets := e.fillSecrets(s.b, src, listimport.DeviceKey(t.Host))
		if len(diff.Extra) > 0 && !cfgRead {
			// The secrets of the configuration, for its lines that are
			// shown (spec 14.35.6: the evidence is always sealed).
			cfgRead = true
			if res, err := importer.Import(p, e.Schema, t.Path, t.Text); err == nil {
				cfgSecrets = e.secretValues(res.Data)
			}
		}
		from := "見本 " + s.file
		for _, it := range diff.Missing {
			parents := hideAll(it.Path, secrets)
			text := hide(it.Text, secrets)
			f := check.New("N-906", check.Warning, t.Host, model.Ref{},
				fmt.Sprintf("見本 %s の行「%s」がありません%s", s.file, text, under(parents)),
				model.KV{Name: "見本", Value: s.file}, model.KV{Name: "親の行", Value: strings.Join(parents, " > ")}, model.KV{Name: "行", Value: text})
			if seen[f.Key] {
				continue
			}
			seen[f.Key] = true
			o.Findings = append(o.Findings, f)
			o.Missing = append(o.Missing, MissingLine{Device: t.Host, From: from, Parents: parents, Text: text, Key: f.Key})
		}
		all := longestFirst(append(append([]string{}, secrets...), cfgSecrets...))
		for _, it := range diff.Extra {
			parents := hideAll(it.Path, all)
			text := hide(it.Text, all)
			f := check.New("N-907", check.Warning, t.Host, model.Ref{},
				fmt.Sprintf("見本 %s の {{#sync}} の中に、見本に無い行「%s」があります%s", s.file, text, under(parents)),
				model.KV{Name: "見本", Value: s.file}, model.KV{Name: "親の行", Value: strings.Join(parents, " > ")}, model.KV{Name: "行", Value: text})
			f.Line = it.Line
			if seen[f.Key] {
				continue
			}
			seen[f.Key] = true
			o.Findings = append(o.Findings, f)
		}
	}
}

func hideAll(lines []string, secrets []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = hide(l, secrets)
	}
	return out
}

// under tells the lines a line stands below.
func under(parents []string) string {
	if len(parents) == 0 {
		return ""
	}
	return "（" + strings.Join(parents, " > ") + " の下）"
}
