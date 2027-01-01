package update

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestLinuxPicksItsOwnFile(t *testing.T) {
	old := fileName
	defer func() { fileName = old }()
	x := strings.Repeat("ab", 32)
	setup(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":"v1.6.0","assets":[`)
		for i, n := range []string{"SuperSIM.exe", "SuperSIM-1.4.0.apk", "SuperSIM-1.6.0-linux-amd64.tar.gz",
			"supersim-debug-1.6.0-1-x86_64.pkg.tar.zst", "SuperSIM-1.6.0-linux-amd64", "supersim-1.6.0-1-x86_64.pkg.tar.zst"} {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w, `{"name":%q,"browser_download_url":"https://x/%s","digest":"sha256:%s"}`, n, n, x)
		}
		fmt.Fprint(w, `]}`)
	}))
	for _, c := range []struct {
		name *regexp.Regexp
		want string
	}{{packageName, "supersim-1.6.0-1-x86_64.pkg.tar.zst"}, {programName, "SuperSIM-1.6.0-linux-amd64"}, {exeName, "SuperSIM.exe"}} {
		fileName = c.name
		if r, err := Latest(context.Background()); err != nil || r.URL != "https://x/"+c.want {
			t.Errorf("want %s, got %+v %v", c.want, r, err)
		}
	}
}

func TestSetProgram(t *testing.T) {
	old := fileName
	defer func() { fileName = old }()
	if SetProgram(t.TempDir()+"/supersim") || fileName != programName {
		t.Error("a loose program was taken for a package")
	}
}
