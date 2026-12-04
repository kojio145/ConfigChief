package packs

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/importer"
	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/schemas"
)

// Spec 14.44.2: a Cisco line with a secret that no column holds goes into
// platform_lines with <secret-n> in its place and the value in the column
// secret; the book the tool writes keeps no such value after the masking.
func TestCiscoPlatformSecretsAreMasked(t *testing.T) {
	fsys, err := FS("cisco_ios")
	if err != nil {
		t.Fatal(err)
	}
	p, err := pack.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := schemas.Load()
	if err != nil {
		t.Fatal(err)
	}
	text := "hostname rt-u09\n!\nenable password 7 dummySampleEnablePw\n" +
		"snmp-server user usr-sample GRP-SAMPLE remote 192.0.2.60 v3 auth sha dummySampleAuthPw priv aes 128 dummySamplePrivPw\n!\nend\n"
	res, err := importer.Import(p, sc, "rt-u09.txt", text)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"enable password 7 <secret-1>": "dummySampleEnablePw",
		"snmp-server user usr-sample GRP-SAMPLE remote 192.0.2.60 v3 auth sha <secret-1> priv aes 128 <secret-2>": "dummySampleAuthPw dummySamplePrivPw",
	}
	for _, r := range res.Data.Tables["platform_lines"].Rows {
		if s, ok := want[r.Get("line")]; ok {
			if r.Get("secret") != s {
				t.Errorf("%q: secret %q", r.Get("line"), r.Get("secret"))
			}
			delete(want, r.Get("line"))
		}
	}
	if len(want) > 0 {
		t.Fatalf("not read: %v", want)
	}

	data, _, err := book.Update(nil, "parameters.xlsx", sc, "ja", book.Change{Data: res.Data})
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := book.MaskSecrets(data, "parameters.xlsx", sc, "ja")
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		all.Write(b)
	}
	for _, s := range []string{"dummySampleEnablePw", "dummySampleAuthPw", "dummySamplePrivPw"} {
		if strings.Contains(all.String(), s) {
			t.Errorf("%s is in the masked book", s)
		}
	}
	if !strings.Contains(all.String(), "enable password 7 &lt;secret-1&gt;") && !strings.Contains(all.String(), "enable password 7 <secret-1>") {
		t.Error("the line with its place of the secret is not in the book")
	}
}
