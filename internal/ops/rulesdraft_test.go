package ops

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/caserule"
	"github.com/xuri/excelize/v2"
)

const draftRouter = `hostname HOST
!
enable secret 5 $1$abcd$abcdefghijklmnopqrstu.
ip domain name example.com
!
interface Loopback0
 ip address ADDR 255.255.255.255
!
interface GigabitEthernet0/0
 description uplink
 no shutdown
!
router ospf 1
 router-id ADDR
!
ip http server
line vty 0 4
 exec-timeout 10 0
 transport input ssh
!
ntp server 203.0.113.123
end
`

// draftRows reads the rows of the draft: by heading.
func draftRows(t *testing.T, e *Env) []map[string]string {
	t.Helper()
	data, err := os.ReadFile(e.Proj.Path(RulesDraft))
	if err != nil {
		t.Fatal(err)
	}
	wb, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer wb.Close()
	rows, err := wb.GetRows(caserule.SheetName)
	if err != nil || len(rows) < 2 {
		t.Fatalf("the sheet of the draft: %v (%d rows)", err, len(rows))
	}
	var out []map[string]string
	for _, r := range rows[1:] {
		m := map[string]string{}
		for i, h := range rows[0] {
			if i < len(r) {
				m[h] = r[i]
			}
		}
		out = append(out, m)
	}
	return out
}

// The lines most devices of a vendor share become rules a person changes
// in Excel; the device that lacks one is told at the next check (spec
// 14.38).
func TestRulesDraft(t *testing.T) {
	files := map[string]string{}
	for i, h := range []string{"rt-d01", "rt-d02", "rt-d03", "rt-d04", "rt-d05"} {
		text := strings.NewReplacer("HOST", h, "ADDR", "198.51.100."+string(rune('1'+i))).Replace(draftRouter)
		if h == "rt-d05" {
			text = strings.Replace(text, " exec-timeout 10 0\n", "", 1)
		}
		files["input/new/"+h+".txt"] = text
	}
	e := newCase(t, files)
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	if _, err := e.WriteRulesDraft(RulesDraftOptions{Share: 101}, at); err == nil {
		t.Error("a share over 100")
	}
	o, err := e.WriteRulesDraft(RulesDraftOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	rows := draftRows(t, e)
	if o.Path != RulesDraft || o.Devices != 5 || o.Rules != len(rows) || o.Stopped != 0 {
		t.Fatalf("outcome = %+v, %d rows", o, len(rows))
	}
	by := map[string]map[string]string{}
	for _, r := range rows {
		by[r["親の行"]+"|"+r["文面"]] = r
		if r["種類"] != caserule.Kinds()[0] || r["対象の機器"] != "vendor:cisco_ios" || r["書き方"] != caserule.MatchExact || !strings.HasPrefix(r["ID"], "D-") {
			t.Errorf("row = %+v", r)
		}
		// Nothing of a device alone, no secret value.
		if strings.Contains(r["文面"], "hostname") || strings.Contains(r["文面"], "198.51.100.") || strings.Contains(r["文面"], "secret") {
			t.Errorf("a line that is no rule: %q", r["文面"])
		}
	}
	if r := by["line vty 0 4|exec-timeout 10 0"]; r == nil || r["ある台"] != "4/5 台" || r["無い台"] != "rt-d05" {
		t.Errorf("the line four of five devices have = %+v", r)
	}
	if r := by["|ntp server 203.0.113.123"]; r == nil || r["ある台"] != "5/5 台" || r["無い台"] != "" {
		t.Errorf("the line all devices have = %+v", r)
	}
	// It is not written over.
	if _, err := e.WriteRulesDraft(RulesDraftOptions{}, at); err == nil || !strings.Contains(err.Error(), "上書きしません") {
		t.Errorf("a second draft = %v", err)
	}
	// The draft is a table of rules: the device that lacks the line is told.
	res, err := e.ConfigCheck(ConfigCheckOptions{BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	var told []string
	for _, f := range res.Items {
		if strings.HasPrefix(f.CaseRule, "D-") {
			told = append(told, f.Device+":"+f.RuleID)
		}
	}
	if strings.Join(told, " ") != "rt-d05:N-903" {
		t.Errorf("the findings of the draft = %v", told)
	}

	// All lines at 100%: the line one device lacks is no rule.
	if err := os.Remove(e.Proj.Path(RulesDraft)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.WriteRulesDraft(RulesDraftOptions{Share: 100}, at); err != nil {
		t.Fatal(err)
	}
	for _, r := range draftRows(t, e) {
		if r["文面"] == "exec-timeout 10 0" {
			t.Errorf("a line four of five devices have, at 100%%: %+v", r)
		}
	}

	// By the head of the host names; one device alone: its lines are
	// written as stopped.
	if err := os.Remove(e.Proj.Path(RulesDraft)); err != nil {
		t.Fatal(err)
	}
	o, err = e.WriteRulesDraft(RulesDraftOptions{Head: 2, Devices: []string{"rt-d01"}}, at)
	if err != nil {
		t.Fatal(err)
	}
	rows = draftRows(t, e)
	if o.Devices != 1 || o.Stopped != len(rows) || len(o.Notes) != 1 || !strings.HasPrefix(rows[0]["ID"], "#D-") || rows[0]["対象の機器"] != "rt*" {
		t.Errorf("one device = %+v, first row %+v", o, rows[0])
	}
	if _, err := e.WriteRulesDraft(RulesDraftOptions{Devices: []string{"rt-zzz"}}, at); err == nil {
		t.Error("a device that is not there")
	}
}
