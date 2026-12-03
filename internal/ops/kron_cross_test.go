package ops

import (
	"strings"
	"testing"
)

// kronToNEC is a made-up Cisco router with the command scheduler (kron),
// EEM applets that run at a time and by hand, a variable of the event
// manager, and a trustpoint of its own (appendix B 12.4.2).
const kronToNEC = `version 15.9
!
hostname rt-k31
!
interface GigabitEthernet0/0
 ip address 192.0.2.1 255.255.255.0
 no shutdown
!
kron occurrence OCC-SAMPLE at 3:00 recurring
 policy-list PL-SAMPLE
kron policy-list PL-SAMPLE
 cli write memory
 cli show version
!
event manager environment _sample_what clock
event manager applet APPLET-SAMPLE
 description sample applet
 event timer cron cron-entry "0 8 * * 1-5"
 action 1.0 cli command "enable"
 action 2.0 cli command "show $_sample_what"
 action 3.0 syslog msg "sample applet ran"
event manager applet APPLET-SAMPLE2
 event none
 action 1.0 cli command "write memory"
!
crypto pki trustpoint TP-SAMPLE-PASTE
 enrollment terminal
 revocation-check none
!
end
`

// The router renewed to NEC IX and to NEC QX (appendix B 12.4.2): the
// scheduled commands and the applets that run at a time become the command
// lists and the scheduler of NEC IX, the jobs and schedules of NEC QX, with
// the commands put into those of the device; the trustpoint is left to be
// put in by hand on NEC IX and is a PKI domain on NEC QX. All is told
// (G-614), nothing stops, nothing is left unused, and the configuration
// reads back the same.
func TestKronToNEC(t *testing.T) {
	for _, c := range []struct {
		vendor, host, model, port string
		want                     []string
		notes                    []string
	}{
		{"nec_ix", "ix-k31", "ix-2ge-8sw", "GigaEthernet0.0",
			[]string{
				"command-action list APPLET-SAMPLE\n  command 1 show clock\n!\n",
				"command-action list APPLET-SAMPLE2\n  command 1 write memory\n!\n",
				"command-action list PL-SAMPLE\n  command 1 write memory\n  command 2 show version\n!\n",
				"scheduler timetable APPLET-SAMPLE datetime 8 0 mon\n",
				"scheduler timetable APPLET-SAMPLE datetime 8 0 fri\n",
				"scheduler timetable PL-SAMPLE datetime 3 0\n",
			},
			[]string{
				"出来事で動く手順 APPLET-SAMPLE を、決まった時刻に打つコマンド APPLET-SAMPLE（1 行）と、その予定（5 件",
				"出来事で動く手順 APPLET-SAMPLE2 を、決まった時刻に打つコマンド APPLET-SAMPLE2（1 行）（予定なし。command-action execute APPLET-SAMPLE2 で手で動かします）",
				"証明書の置き場所 TP-SAMPLE-PASTE は書きません",
			}},
		{"nec_qx", "qx-k31", "qx-24ge-4xge", "Vlan-interface10",
			[]string{
				"scheduler job APPLET-SAMPLE\n command 1 display clock\n#\n",
				"scheduler job PL-SAMPLE\n command 1 save force\n command 2 display version\n#\n",
				"scheduler schedule APPLET-SAMPLE-5\n job APPLET-SAMPLE\n time repeating at 8:00 week-day fri\n#\n",
				"scheduler schedule OCC-SAMPLE\n job PL-SAMPLE\n time repeating at 3:00\n#\n",
				"pki domain TP-SAMPLE-PASTE\n undo crl check enable\n#\n",
			},
			[]string{
				"出来事で動く手順 APPLET-SAMPLE を、決まった時刻に打つコマンド APPLET-SAMPLE（1 行）と、その予定（5 件",
				"決まった時刻に打つコマンド PL-SAMPLE: コマンドを NEC QX の書き方に直して書きます（write memory → save force、show version → display version）",
				"証明書を貼り付けて入れる指定は、NEC QX の PKI ドメインに書く行がありません",
			}},
	} {
		t.Run(c.vendor, func(t *testing.T) {
			e := newCase(t, map[string]string{"input/old/rt-k31.txt": kronToNEC})
			if _, err := e.RunImport("old", "", at); err != nil {
				t.Fatal(err)
			}
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-k31", "新ホスト名", c.host)
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-k31", "新メーカー", c.vendor)
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-k31", "新機種", c.model)
			if _, err := e.RunImport("old", "", at); err != nil {
				t.Fatal(err)
			}
			setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "GigabitEthernet0/0", "新 IF 名", c.port)
			if _, err := e.MakeBook("old", false, at); err != nil {
				t.Fatal(err)
			}
			o, err := e.Generate(GenOptions{}, at)
			if err != nil {
				t.Fatal(err)
			}
			var told []string
			for _, f := range o.Items {
				switch f.RuleID {
				case "G-601", "G-602", "G-604", "G-605", "G-607":
					t.Errorf("told: %s %s %s", f.RuleID, f.Ref.Table, f.Message)
				case "G-614":
					told = append(told, f.Message)
				}
			}
			for _, n := range c.notes {
				found := false
				for _, m := range told {
					if strings.Contains(m, n) {
						found = true
					}
				}
				if !found {
					t.Errorf("not told: %s\n(told: %s)", n, strings.Join(told, "\n"))
				}
			}
			if len(o.Devices) != 1 || o.Devices[0].State != GenWritten {
				t.Fatalf("devices: %+v", o.Devices)
			}
			text := strings.ReplaceAll(read(t, e, o.Devices[0].File), "\r\n", "\n")
			for _, want := range c.want {
				if !strings.Contains(text, want) {
					t.Errorf("the configuration lacks:\n%s\n---\n%s", want, text)
				}
			}
			for _, not := range []string{"kron", "event manager", "crypto pki", "command 1 enable", "syslog msg"} {
				if strings.Contains(text, not) {
					t.Errorf("the configuration has %q:\n%s", not, text)
				}
			}
		})
	}
}
