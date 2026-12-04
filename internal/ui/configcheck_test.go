package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The screen of the check of new configurations (spec 14.35): the bases
// before the run, the table of signals, one device with the findings on its
// lines, and findings approved together.
func TestConfigCheckScreen(t *testing.T) {
	files := map[string]string{}
	for _, n := range []string{"rt-a01", "rt-a02", "ix-a01"} {
		data, err := os.ReadFile(filepath.Join("..", "ops", "testdata", "newcheck", n+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		files["input/new/"+n+".txt"] = string(data)
	}
	s, dir := newSession(t, files)
	// The bundled rules are left out: the counts below are of the rest.
	cfg, err := os.ReadFile(filepath.Join(dir, "project.yaml"))
	if err != nil || !strings.Contains(string(cfg), "disable: []") {
		t.Fatalf("project.yaml: %v", err)
	}
	if err := writeTestFile(filepath.Join(dir, "project.yaml"), []byte(strings.Replace(string(cfg), "disable: []", `disable: ["B-*"]`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfigCheckDevice("rt-a01"); err == nil {
		t.Error("a device before any check")
	}
	st, err := s.ConfigCheckStart()
	if err != nil || st.NewFiles != 3 || len(st.Bases) != 5 || st.Bases[0].Usable || st.Bases[0].Why == "" || len(st.Categories) != 9 {
		t.Fatalf("start = %+v, %v", st, err)
	}
	noNull(t, "the start", st)

	v, err := s.RunConfigCheck(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	noNull(t, "the result", v)
	if v.Summary != "不合格 1 台・要確認 0 台・合格 2 台" || len(v.Devices) != 3 || v.Devices[0].Host != "rt-a01" || v.Devices[0].VerdictWord != "不合格" {
		t.Fatalf("result = %+v", v)
	}
	if c := v.Devices[0].Signals["unread"]; c.Mark != "▲1" || c.Tone != "check" {
		t.Errorf("the cell = %+v", c)
	}
	if c := v.Devices[0].Signals["book"]; c.Ran || c.Mark != "―" || c.Why == "" {
		t.Errorf("the cell of the book = %+v", c)
	}

	// The same finding of many devices as one row (spec 14.37.2): the
	// kinds hold every finding, and the keys to approve them by.
	total, keyed := 0, false
	for _, k := range v.Kinds {
		total += k.Count
		if k.Rule == "V-114" {
			t.Errorf("a device is told to have no model: %+v", k)
		}
		if k.Rule == "N-901" {
			keyed = keyed || (len(k.Keys) == 1 && k.Tone == "check" && k.Sign == "▲" && len(k.Devices) == 1 && k.Devices[0] == "rt-a01" && k.Fix != "")
		}
	}
	if len(v.Kinds) == 0 || !keyed || v.Kinds[0].Tone != "fail" {
		t.Errorf("kinds = %+v", v.Kinds)
	}
	if total == 0 {
		t.Error("the kinds hold no finding")
	}

	d, err := s.ConfigCheckDevice("rt-a01")
	if err != nil {
		t.Fatal(err)
	}
	noNull(t, "the device", d)
	var unread string
	for _, f := range d.Findings {
		if f.Rule == "N-901" {
			unread = f.Key
			if f.Text != "made-up-feature alpha" || f.Line != 6 {
				t.Errorf("N-901 = %+v", f)
			}
		}
	}
	if unread == "" || d.Lines[5].Tone != "unread" || d.Lines[6].Tone != "unread" || d.Lines[14].Tone != "fail" || d.Lines[0].Tone != "" {
		t.Fatalf("lines = %+v", d.Lines[:16])
	}

	a, err := s.ApproveConfigCheck([]string{unread}, "検証で確認", "担当A")
	if err != nil || !strings.HasPrefix(a.Message, "1 件を承認しました") || a.Devices[0].Signals["unread"].Mark != "✓1" || a.By != "担当A" {
		t.Fatalf("approved = %+v, %v", a, err)
	}
	d, _ = s.ConfigCheckDevice("rt-a01")
	if d.Lines[5].Tone != "approved" {
		t.Errorf("the approved line = %+v", d.Lines[5])
	}

	// A draft of the table of rules from the configurations (spec 14.38).
	dr, err := s.WriteRulesDraft(0, 0, nil)
	if err != nil || dr.Path != "rules/draft.xlsx" || dr.Rules == 0 || dr.Devices != 3 {
		t.Fatalf("draft = %+v, %v", dr, err)
	}
	noNull(t, "the draft", dr)
	if err := os.Remove(filepath.Join(dir, "rules", "draft.xlsx")); err != nil {
		t.Fatal(err)
	}

	// One device, no base.
	v, err = s.RunConfigCheck([]string{}, []string{"ix-a01"})
	if err != nil || v.Summary != "不合格 0 台・要確認 0 台・合格 1 台" {
		t.Errorf("one device = %+v, %v", v, err)
	}
	if _, err := s.RunConfigCheck([]string{"book"}, nil); err == nil {
		t.Error("a base that cannot be used")
	}
}

// What the screen takes from the tool to look as the reports do: the
// colours of the tones, the marks of the verdicts and the cells, the row
// （案件全体） and its findings; and the template of the table of rules.
func TestConfigCheckScreenLook(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "ops", "testdata", "newcheck", "ix-a01.txt"))
	if err != nil {
		t.Fatal(err)
	}
	s, dir := newSession(t, map[string]string{"input/new/ix-a01.txt": string(data), "input/new/empty.txt": ""})
	st, err := s.ConfigCheckStart()
	if err != nil || st.Tones["fail"].Fill == "" || st.Tones["pass"].Ink == "" || len(st.Tones) < 8 {
		t.Fatalf("tones = %+v, %v", st.Tones, err)
	}
	v, err := s.RunConfigCheck([]string{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ix := v.Devices[0]
	if ix.Host != "ix-a01" || ix.VerdictMark == "" || ix.VerdictTone != ix.Verdict || ix.Signals["value"].Title == "" || ix.Signals["unread"].Text != ix.Signals["unread"].Mark {
		t.Errorf("row = %+v", ix)
	}
	if v.WholeRow.Host != WholeHost || v.WholeRow.Verdict != "fail" || v.WholeRow.Signals["unread"].Mark != "✕1" || len(v.Whole) != 1 || v.Whole[0].Tone != "fail" || v.Whole[0].Sign != "✕" {
		t.Fatalf("whole = %+v / %+v", v.WholeRow, v.Whole)
	}
	w, err := s.ConfigCheckDevice(WholeHost)
	if err != nil || len(w.Findings) != 1 || w.Findings[0].Rule != "N-902" || w.Row.Host != WholeHost {
		t.Fatalf("the device （案件全体） = %+v, %v", w, err)
	}
	noNull(t, "the device （案件全体）", w)

	rel, err := s.WriteRulesTemplate()
	if err != nil || rel != "rules/rules.xlsx" {
		t.Fatalf("template = %q, %v", rel, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "rules", "rules.xlsx")); err != nil {
		t.Error(err)
	}
	if _, err := s.WriteRulesTemplate(); err == nil || !strings.Contains(err.Error(), "上書きしません") {
		t.Errorf("a second template = %v", err)
	}
}
