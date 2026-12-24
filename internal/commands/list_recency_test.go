package commands

import (
	"strings"
	"testing"
	"time"

	apiPkg "github.com/devdashproject/devdash-cli/internal/api"
)

func recencyBeads() []apiPkg.Bead {
	return []apiPkg.Bead{
		{ID: "a0000000-0000-0000-0000-000000000001", Subject: "Old urgent", Status: "pending", Priority: 0, CreatedAt: at(1), UpdatedAt: at(1)},
		{ID: "a0000000-0000-0000-0000-000000000002", Subject: "Fresh low", Status: "in_progress", Priority: 3, CreatedAt: at(2), UpdatedAt: at(50)},
		{ID: "a0000000-0000-0000-0000-000000000003", Subject: "Middle", Status: "blocked", Priority: 2, CreatedAt: at(30), UpdatedAt: at(20)},
		{ID: "a0000000-0000-0000-0000-000000000004", Subject: "Done", Status: "completed", Priority: 2, CreatedAt: at(4), UpdatedAt: at(59)},
	}
}

func assertOrder(t *testing.T, out string, want ...string) {
	t.Helper()
	last := -1
	for _, w := range want {
		i := strings.Index(out, w)
		if i < 0 || i < last {
			t.Fatalf("want order %v, got:\n%s", want, out)
		}
		last = i
	}
}

func TestListSortUpdatedNewestFirst(t *testing.T) {
	run := newTestEnv(t, recencyBeads())
	out, err := run("list", "--sort=updated")
	if err != nil {
		t.Fatal(err)
	}
	assertOrder(t, out, "Done", "Fresh low", "Middle", "Old urgent")
}

func TestListSortCreatedNewestFirst(t *testing.T) {
	run := newTestEnv(t, recencyBeads())
	out, err := run("list", "--sort=created")
	if err != nil {
		t.Fatal(err)
	}
	assertOrder(t, out, "Middle", "Done", "Fresh low", "Old urgent")
}

func TestListDefaultSortStillPriority(t *testing.T) {
	run := newTestEnv(t, recencyBeads())
	out, err := run("list")
	if err != nil {
		t.Fatal(err)
	}
	assertOrder(t, out, "Old urgent", "Middle", "Fresh low")
	if strings.Contains(out, "ago)") || strings.Contains(out, "(updated") {
		t.Errorf("default output must not include dates, got:\n%s", out)
	}
}

func TestListLimitAppliesAfterFilterAndSort(t *testing.T) {
	run := newTestEnv(t, recencyBeads())
	out, err := run("list", "--status=open", "--sort=updated", "--limit=1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Fresh low") || strings.Contains(out, "Middle") || strings.Contains(out, "Done") {
		t.Errorf("limit=1 of open sorted by updated should keep only 'Fresh low', got:\n%s", out)
	}
	if !strings.Contains(out, "Showing 1 of 3") {
		t.Errorf("expected truncation notice, got:\n%s", out)
	}
}

func TestListDatesSuffix(t *testing.T) {
	run := newTestEnv(t, recencyBeads())
	out, err := run("list", "--dates", "--status=blocked")
	if err != nil {
		t.Fatal(err)
	}
	// Fixture times are fixed in 2026-10, so they render as a plain date.
	if !strings.Contains(out, "(updated 2026-10-04)") {
		t.Errorf("want (updated <date>) suffix, got:\n%s", out)
	}
	out, err = run("list", "--dates", "--sort=created", "--status=blocked")
	if err != nil || !strings.Contains(out, "(created 2026-10-04)") {
		t.Errorf("--sort=created should label dates created, got %q (%v)", out, err)
	}
}

func TestListInvalidSortAndLimit(t *testing.T) {
	run := newTestEnv(t, recencyBeads())
	if _, err := run("list", "--sort=bogus"); err == nil || !strings.Contains(err.Error(), "priority, updated, or created") {
		t.Errorf("invalid --sort should list allowed values, got: %v", err)
	}
	if _, err := run("list", "--limit=-1"); err == nil {
		t.Error("negative --limit should fail")
	}
}

func TestListEmptyResultExplainsFilters(t *testing.T) {
	run := newTestEnv(t, recencyBeads())
	out, err := run("list", "--status=failed")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"status=failed", "0 of 4 issues", "3 open", "most recent update 2026-10-04"} {
		if !strings.Contains(out, want) {
			t.Errorf("empty-result message missing %q, got:\n%s", want, out)
		}
	}
}

func TestExplainEmptyProjectWithNoIssues(t *testing.T) {
	msg := explainEmpty(nil, "47eb046a-b02a-41b4-926f-8bc7138ab470", listFilters{status: "open"}, time.Now())
	if !strings.Contains(msg, "the project has no issues") || !strings.Contains(msg, "47eb046a") {
		t.Errorf("got %q", msg)
	}
}
