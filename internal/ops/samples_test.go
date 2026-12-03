package ops

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/check"
)

// The new configurations of the samples' case.
const (
	smpA01 = `hostname rt-a01
!
interface GigabitEthernet0/0
 description to the center
 ip address 192.0.2.1 255.255.255.252
!
ip route 203.0.113.0 255.255.255.0 192.0.2.2
ip route 203.0.113.128 255.255.255.128 192.0.2.2
ip route 0.0.0.0 0.0.0.0 192.0.2.2
ntp server 192.0.2.123
end
`
	smpA02 = `hostname rt-a02
!
interface GigabitEthernet0/0
 ip address 192.0.2.5 255.255.255.252
 no ip proxy-arp
!
ip route 203.0.113.0 255.255.255.0 192.0.2.6
end
`
	smpB01 = "hostname rt-b01\n!\nend\n"
	smpIX  = "hostname ix-a01\n!\nip route default GigaEthernet0.1\n!\n"
	smpQX  = "#\n sysname sw-q01\n#\n"
)

// The samples: one for every device, one per vendor, one of a group, one of
// a host; a wrong one; and files that are not read.
var smpFiles = map[string]string{
	"samples/_all.txt": "hostname {{*}}\n",
	"samples/cisco_ios.txt": `{{! the WAN side of the branches}}
interface GigabitEthernet0/0
 ip address {{wan}} {{*}}
 no ip proxy-arp
{{#if site=site-a}}
{{#sync ip route}}
{{#each routes}}
ip route {{dst}} {{nh}}
{{/each}}
{{/sync}}
{{/if}}
`,
	"samples/@branch.txt":  "ntp server {{*}}\nclock timezone JST 9 0\n",
	"samples/RT-A01.txt":   "hostname {{devices.hostname}}\n",
	"samples/nec_ix.txt":   "ip ufs-cache enable\nip route default {{*}}\n",
	"samples/nec_qx.txt":   " description {{**}} x\n",
	"samples/rt-z99.txt":   "hostname rt-z99\n",
	"samples/.hidden.txt":  "{{wrong\n",
	"samples/~$open.txt":   "{{wrong\n",
	"samples/memo.md":      "{{wrong\n",
	"input/new/rt-a01.txt": smpA01,
	"vars/sites.yaml": `version: 1
file: sites.csv
header_row: 1
device: {column: ホスト名}
vars:
  - {name: site, column: 拠点}
  - {name: wan, column: WAN IP}
`,
	"vars/routes.yaml":          fillRoutesRule,
	"input/customer/sites.csv":  "ホスト名,拠点,WAN IP\nrt-a01,site-a,192.0.2.1\nrt-a02,site-a,192.0.2.5\nrt-b01,site-b,\n",
	"input/customer/routes.csv": fillRoutesCSV,
}

func smpTargets() []SampleTarget {
	return []SampleTarget{
		{Host: "rt-a01", Pack: "cisco_ios", Group: "branch", Path: "input/new/rt-a01.txt", Text: smpA01},
		{Host: "rt-a02", Pack: "cisco_ios", Path: "input/new/rt-a02.txt", Text: smpA02},
		{Host: "rt-b01", Pack: "cisco_ios", Path: "input/new/rt-b01.txt", Text: smpB01},
		{Host: "ix-a01", Pack: "nec_ix", Path: "input/new/ix-a01.txt", Text: smpIX},
		{Host: "sw-q01", Pack: "nec_qx", Path: "input/new/sw-q01.txt", Text: smpQX},
	}
}

func smpCase(t *testing.T) (*Env, *book.Book) {
	t.Helper()
	e := newCase(t, smpFiles)
	if _, err := e.MakeBook("new", false, at); err != nil {
		t.Fatal(err)
	}
	_, bk, err := e.readBook()
	if err != nil || bk == nil {
		t.Fatalf("book: %v", err)
	}
	return e, bk
}

func smpFindings(o *SampleOutcome) map[string][]string {
	out := map[string][]string{}
	for _, f := range o.Findings {
		k := f.Device + " " + f.RuleID
		out[k] = append(out[k], f.Message)
	}
	return out
}

func TestMatchSamples(t *testing.T) {
	e, bk := smpCase(t)
	if !e.HasSamples() {
		t.Fatal("HasSamples")
	}
	o, err := e.matchSamples(smpTargets(), bk)
	if err != nil {
		t.Fatal(err)
	}
	got := smpFindings(o)
	want := map[string][]string{
		"rt-a01 N-906": {
			"見本 @branch.txt の行「clock timezone JST 9 0」がありません",
			"見本 cisco_ios.txt の行「no ip proxy-arp」がありません（interface GigabitEthernet0/0 の下）",
		},
		"rt-a01 N-907": {"見本 cisco_ios.txt の {{#sync}} の中に、見本に無い行「ip route 0.0.0.0 0.0.0.0 192.0.2.2」があります"},
		"ix-a01 N-906": {"見本 nec_ix.txt の行「ip ufs-cache enable」がありません"},
		// The vendor of sw-q01 names a device by "sysname".
		"sw-q01 N-906": {"見本 _all.txt の行「hostname {{*}}」がありません"},
		" N-906":       {"見本 samples/nec_qx.txt を使えません（書き方の誤り）: 1 行目: {{**}} は行の残り全部に当たります。行の終わりに書きます"},
	}
	if len(got) != len(want) {
		t.Errorf("findings: %v", got)
	}
	for k, msgs := range want {
		if strings.Join(got[k], "\n") != strings.Join(msgs, "\n") {
			t.Errorf("%s:\n%s\nwant\n%s", k, strings.Join(got[k], "\n"), strings.Join(msgs, "\n"))
		}
	}
	for _, f := range o.Findings {
		switch {
		case f.Device == "":
			if f.Severity != check.Error || !f.Firm {
				t.Errorf("the wrong sample: %+v", f)
			}
		case f.Severity != check.Warning || f.Firm:
			t.Errorf("%+v", f)
		case f.RuleID == "N-907" && f.Line != 9:
			t.Errorf("N-907 line: %d", f.Line)
		}
	}
	// The samples put on each device, by file name.
	looked := map[string]string{}
	for h, l := range o.Looked {
		looked[h] = strings.Join(l, " ")
	}
	wantLooked := map[string]string{
		"rt-a01": "@branch.txt RT-A01.txt _all.txt cisco_ios.txt",
		"rt-a02": "_all.txt cisco_ios.txt",
		"rt-b01": "_all.txt",
		"ix-a01": "_all.txt nec_ix.txt",
		"sw-q01": "_all.txt",
	}
	for h, l := range wantLooked {
		if looked[h] != l {
			t.Errorf("looked %s: %q", h, looked[h])
		}
	}
	// rt-b01 has no WAN address; the sample of sw-q01 is wrong.
	if s := o.Skipped["rt-b01"]; !strings.Contains(s, "見本 cisco_ios.txt: ") || !strings.Contains(s, "「wan」の値が空です") {
		t.Errorf("skipped rt-b01: %q", s)
	}
	if s := o.Skipped["sw-q01"]; !strings.Contains(s, "見本 nec_qx.txt: 書き方に誤りがあるため") {
		t.Errorf("skipped sw-q01: %q", s)
	}
	if len(o.Skipped) != 2 {
		t.Errorf("skipped: %v", o.Skipped)
	}
	// The lines that are missing, with their parents.
	var miss []string
	for _, m := range o.Missing {
		miss = append(miss, m.Device+"|"+m.From+"|"+strings.Join(m.Parents, ">")+"|"+m.Text)
	}
	if strings.Join(miss, "\n") != "rt-a01|見本 @branch.txt||clock timezone JST 9 0\nrt-a01|見本 cisco_ios.txt|interface GigabitEthernet0/0|no ip proxy-arp\nix-a01|見本 nec_ix.txt||ip ufs-cache enable\nsw-q01|見本 _all.txt||hostname {{*}}" {
		t.Errorf("missing:\n%s", strings.Join(miss, "\n"))
	}
	// A sample no device takes is told.
	if n := strings.Join(o.Notes, "\n"); !strings.Contains(n, "見本 samples/rt-z99.txt は、どの機器にも当たりませんでした") {
		t.Errorf("notes: %s", n)
	}
	// The inputs: the samples read, the variable rules and the lists used.
	var in []string
	for _, f := range o.Inputs {
		if len(f.SHA256) != 64 {
			t.Errorf("%s: %q", f.Path, f.SHA256)
		}
		in = append(in, f.Path)
	}
	if strings.Join(in, " ") != "input/customer/routes.csv input/customer/sites.csv samples/@branch.txt samples/RT-A01.txt samples/_all.txt samples/cisco_ios.txt samples/nec_ix.txt samples/nec_qx.txt samples/rt-z99.txt vars/routes.yaml vars/sites.yaml" {
		t.Errorf("inputs: %v", in)
	}
}

func TestMatchSamplesKeys(t *testing.T) {
	e, bk := smpCase(t)
	keys := func(text string) map[string]string {
		tg := smpTargets()[:1]
		tg[0].Text = text
		o, err := e.matchSamples(tg, bk)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, f := range o.Findings {
			if f.Device != "" {
				out[f.Message] = f.Key
			}
		}
		return out
	}
	a := keys(smpA01)
	// Other values where the sample has {{*}}, and the lines moved: the
	// same findings with the same keys.
	b := keys(strings.Replace(strings.Replace(smpA01, "192.0.2.123", "198.51.100.123", 1), "!\n", "!\n!\n!\n", 1))
	if len(a) != 3 || len(b) != 3 {
		t.Fatalf("a %v b %v", a, b)
	}
	for m, k := range a {
		if b[m] != k {
			t.Errorf("%s: %s, then %s", m, k, b[m])
		}
	}
}

func TestMatchSamplesNoBook(t *testing.T) {
	e, _ := smpCase(t)
	// Without a book, the sample with {{表.列}} is wrong, and no group
	// sample is put on.
	tg := smpTargets()
	for i := range tg {
		tg[i].Group = ""
	}
	o, err := e.matchSamples(tg, nil)
	if err != nil {
		t.Fatal(err)
	}
	var whole []string
	for _, f := range o.Findings {
		if f.Device == "" {
			whole = append(whole, f.Message)
		}
	}
	if len(whole) != 2 || !strings.Contains(whole[0], "samples/RT-A01.txt を使えません（書き方の誤り）: 1 行目: 「devices.hostname」: パラメータブックがありません") {
		t.Errorf("whole: %v", whole)
	}
	for _, s := range o.Looked["rt-a01"] {
		if s == "@branch.txt" || s == "RT-A01.txt" {
			t.Errorf("looked: %v", o.Looked["rt-a01"])
		}
	}
}

func TestMatchSamplesNone(t *testing.T) {
	e := newCase(t, map[string]string{"samples/.hidden.txt": "x\n", "samples/memo.md": "x\n"})
	if e.HasSamples() {
		t.Fatal("HasSamples")
	}
	o, err := e.matchSamples(smpTargets(), nil)
	if err != nil || len(o.Findings) != 0 || len(o.Inputs) != 0 {
		t.Fatalf("%+v %v", o, err)
	}
}
