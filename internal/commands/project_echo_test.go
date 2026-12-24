package commands

import (
	"strings"
	"testing"

	apiPkg "github.com/devdashproject/devdash-cli/internal/api"
	"github.com/devdashproject/devdash-cli/internal/config"
)

func TestListEchoesProjectWhenChosenViaFlag(t *testing.T) {
	run := newTestEnv(t, apiPkg.SampleBeads())
	for _, cmd := range []string{"list", "ready", "blocked", "stale", "stats"} {
		out, err := run(cmd, "--project=test-project-id")
		if err != nil {
			t.Fatalf("%s failed: %v", cmd, err)
		}
		if !strings.Contains(out, "Project: ") || !strings.Contains(out, "via --project") {
			t.Errorf("%s --project should echo the project, got:\n%s", cmd, out)
		}
	}
}

func TestListDoesNotEchoProjectForLinkedRepo(t *testing.T) {
	run := newTestEnv(t, apiPkg.SampleBeads())
	out, err := run("list")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Project: ") {
		t.Errorf("no echo expected when the project is not overridden, got:\n%s", out)
	}
}

func TestProjectSourceFromEnv(t *testing.T) {
	t.Setenv("DD_PROJECT_ID", "envproj-0000")
	t.Setenv("DD_TOKEN_FILE", "")
	t.Chdir(t.TempDir())
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProjectID != "envproj-0000" || cfg.ProjectSource != config.ProjectSourceEnv {
		t.Errorf("got id=%q source=%q", cfg.ProjectID, cfg.ProjectSource)
	}
}

func TestProjectEchoResolvesNameFromPrefix(t *testing.T) {
	p := apiPkg.SampleProjects()[0]
	run := newTestEnv(t, apiPkg.SampleBeads())
	out, err := run("list", "--project="+p.ID[:6])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Project: "+p.Name+" (") {
		t.Errorf("want project name %q in echo, got:\n%s", p.Name, out)
	}
}
