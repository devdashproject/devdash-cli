package commands

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	apiPkg "github.com/devdashproject/devdash-cli/internal/api"
	"github.com/devdashproject/devdash-cli/internal/config"
)

func runProjectList(t *testing.T, body string, args ...string) (url.Values, string) {
	t.Helper()
	var got url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	deps := &Deps{
		Cfg:    &config.Config{ProjectID: "p", APIURL: server.URL, Token: "t", ConfigDir: t.TempDir()},
		Client: apiPkg.New(server.URL, "t", Version),
	}
	root := NewRootCmd(deps)
	root.SetArgs(append([]string{"project", "list"}, args...))
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := root.Execute()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	if err != nil {
		t.Fatalf("project list failed: %v", err)
	}
	return got, string(out)
}

const projNew = `[{"id":"aaaa1111-0000-0000-0000-000000000001","name":"Alpha","githubRepo":"o/alpha","lastActivityAt":"2020-01-02T03:04:05Z","openIssueCount":7},
{"id":"bbbb2222-0000-0000-0000-000000000002","name":"Beta","lastActivityAt":null,"openIssueCount":0}]`
const projOld = `[{"id":"aaaa1111-0000-0000-0000-000000000001","name":"Alpha","githubRepo":"o/alpha"}]`

func TestProjectListDefaultUnchanged(t *testing.T) {
	q, out := runProjectList(t, projNew)
	if len(q) != 0 {
		t.Errorf("no query expected, got %v", q)
	}
	if out != "aaaa1111  Alpha (o/alpha)\nbbbb2222  Beta\n" {
		t.Errorf("default output changed:\n%q", out)
	}
}

func TestProjectListSortQLong(t *testing.T) {
	q, out := runProjectList(t, projNew, "--sort=recent", "--q=a b", "--long")
	if q.Get("sort") != "recent" || q.Get("q") != "a b" {
		t.Errorf("query not sent: %v", q)
	}
	if !strings.Contains(out, "Alpha (o/alpha)  7 open · active 2020-01-02") {
		t.Errorf("long output wrong:\n%s", out)
	}
	if !strings.Contains(out, "Beta  0 open\n") {
		t.Errorf("null activity should omit active part:\n%s", out)
	}
}

func TestProjectListLongOlderServer(t *testing.T) {
	_, out := runProjectList(t, projOld, "--long")
	if out != "aaaa1111  Alpha (o/alpha)\n" {
		t.Errorf("missing fields must not print columns:\n%q", out)
	}
}
