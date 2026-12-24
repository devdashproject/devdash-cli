package commands

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/devdashproject/devdash-cli/internal/api"
	"github.com/devdashproject/devdash-cli/internal/output"
	"github.com/devdashproject/devdash-cli/internal/resolve"
	"github.com/spf13/cobra"
)

func newListCmd(d *Deps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List issues",
		Long: `List all issues for the current project, sorted by priority.

Results can be narrowed with --status (pending, in_progress, blocked,
completed, ready, failed, archived, or the shorthand open), --since (accepts relative durations
like 2h, 3d, 1w or an absolute YYYY-MM-DD date filtering on updatedAt),
--parent (show only children of a specific issue), and --mine (show
only issues assigned to you). --tree indents children under their parents.

By default issues are sorted by priority, then sort order (see 'update
--sort-order'), then oldest first. Use --sort=updated or --sort=created to
list the newest first instead, --limit=N to keep only the first N after
filtering and sorting, and --dates to append each issue's age, e.g.
"(updated 3d ago)". "Most recent open work":

  devdash list --status=open --sort=updated --limit=10 --dates

The "open" shorthand enumerates the whole active backlog in one call —
pending, in_progress, and blocked beads together — so a whole-backlog
sweep cannot miss one of those buckets.

When no issues match the filters, a message explaining why (counts, filters,
newest update) is printed to stderr.

Icons: ○ pending  ● in progress  ⊘ blocked  ✓ completed  ✗ failed`,
		RunE: func(cmd *cobra.Command, args []string) error {
			pid, err := d.requireProject(cmd)
			if err != nil {
				return err
			}
			d.noteProject(cmd, pid)

			if v, _ := cmd.Flags().GetString("status"); v != "" {
				if err := validateStatus(v, "open"); err != nil {
					return err
				}
			}
			sortMode, _ := cmd.Flags().GetString("sort")
			if sortMode != "priority" && sortMode != "updated" && sortMode != "created" {
				return fmt.Errorf("invalid --sort %q (want priority, updated, or created)", sortMode)
			}
			limit, _ := cmd.Flags().GetInt("limit")
			if limit < 0 {
				return fmt.Errorf("--limit must be 0 (no limit) or greater, got %d", limit)
			}
			showDates, _ := cmd.Flags().GetBool("dates")

			beads, err := api.FetchAll[api.Bead](d.Client, "/beads?projectId="+pid)
			if err != nil {
				return err
			}

			statusFilter, _ := cmd.Flags().GetString("status")
			since, _ := cmd.Flags().GetString("since")
			parent, _ := cmd.Flags().GetString("parent")
			mine, _ := cmd.Flags().GetBool("mine")

			var sinceFilter string
			if since != "" {
				sinceFilter, err = output.FormatSinceISO(since)
				if err != nil {
					return err
				}
			}

			var currentUserID string
			if mine {
				user, err := api.JSON[api.CurrentUser](d.Client.Get("/auth/me"))
				if err != nil {
					return err
				}
				currentUserID = user.ID
			}

			if parent != "" {
				// Accept short IDs and local IDs, like every other command
				if parent, err = resolve.ID(parent, beads); err != nil {
					return fmt.Errorf("--parent: %w", err)
				}
			}

			var filtered []api.Bead
			for _, b := range beads {
				if !statusMatches(b, statusFilter) {
					continue
				}
				if sinceFilter != "" && b.UpdatedAt.Format("2006-01-02T15:04:05.000Z") < sinceFilter {
					continue
				}
				if parent != "" && b.ParentBeadID != parent {
					continue
				}
				if mine && b.AssignedTo != currentUserID {
					continue
				}
				filtered = append(filtered, b)
			}

			sort.SliceStable(filtered, func(i, j int) bool {
				switch sortMode {
				case "updated":
					if !filtered[i].UpdatedAt.Equal(filtered[j].UpdatedAt.Time) {
						return filtered[i].UpdatedAt.After(filtered[j].UpdatedAt.Time)
					}
				case "created":
					if !filtered[i].CreatedAt.Equal(filtered[j].CreatedAt.Time) {
						return filtered[i].CreatedAt.After(filtered[j].CreatedAt.Time)
					}
				}
				return listLess(filtered[i], filtered[j])
			})

			if len(filtered) == 0 {
				fmt.Fprintln(os.Stderr, explainEmpty(beads, pid, listFilters{
					status: statusFilter, since: since, parent: parent, mine: mine,
				}, time.Now()))
				return nil
			}

			if limit > 0 && len(filtered) > limit {
				fmt.Fprintf(os.Stderr, "Showing %d of %d (use --limit=0 for all)\n", limit, len(filtered))
				filtered = filtered[:limit]
			}

			line := output.FormatListLine
			if showDates {
				now := time.Now()
				which := "updated"
				if sortMode == "created" {
					which = "created"
				}
				line = func(b api.Bead) string {
					t := b.UpdatedAt.Time
					if which == "created" {
						t = b.CreatedAt.Time
					}
					return fmt.Sprintf("%s (%s %s)", output.FormatListLine(b), which, output.FormatAge(t, now))
				}
			}

			if tree, _ := cmd.Flags().GetBool("tree"); tree {
				printTree(filtered, line)
				return nil
			}
			for _, b := range filtered {
				fmt.Println(line(b))
			}
			return nil
		},
	}
	cmd.Flags().String("status", "", "Filter by status: pending, ready, in_progress, completed, blocked, failed, archived, or open (pending+in_progress+blocked)")
	cmd.Flags().String("since", "", "Filter by updatedAt (Nh, Nd, Nw, or YYYY-MM-DD)")
	cmd.Flags().String("parent", "", "Filter by parent bead ID")
	cmd.Flags().Bool("mine", false, "Show only issues assigned to you")
	cmd.Flags().Bool("tree", false, "Show children indented under their parents")
	cmd.Flags().String("sort", "priority", "Sort order: priority (default), updated (newest first), or created (newest first)")
	cmd.Flags().Int("limit", 0, "Show at most N issues after filtering and sorting (0 = no limit)")
	cmd.Flags().Bool("dates", false, "Append each issue's age: (updated 3d ago), or (created ...) with --sort=created")
	return cmd
}

// statusMatches reports whether bead b passes the --status filter. Alongside
// exact matches on a stored status (pending, in_progress, blocked, completed,
// failed) it understands the shorthand "open": the active backlog of pending,
// in_progress, and blocked beads, enumerable in a single call so a whole-backlog
// sweep cannot miss one of those buckets — blocked was the bucket missed during
// the 2026-07-16 cull. Terminal states (completed, failed) are excluded.
func statusMatches(b api.Bead, filter string) bool {
	switch filter {
	case "":
		return true
	case "open":
		return b.Status == "pending" || b.Status == "in_progress" || b.Status == "blocked"
	default:
		return b.Status == filter
	}
}

// listLess orders issues by priority, then explicit sort order (unset last),
// then creation time (oldest first).
func listLess(a, b api.Bead) bool {
	if a.Priority != b.Priority {
		return a.Priority < b.Priority
	}
	if (a.SortOrder == nil) != (b.SortOrder == nil) {
		return a.SortOrder != nil
	}
	if a.SortOrder != nil && *a.SortOrder != *b.SortOrder {
		return *a.SortOrder < *b.SortOrder
	}
	return a.CreatedAt.Before(b.CreatedAt.Time)
}

// printTree prints issues with children indented under their parents. Issues
// whose parent isn't in the list are shown at the top level.
func printTree(beads []api.Bead, line func(api.Bead) string) {
	inList := make(map[string]bool, len(beads))
	for _, b := range beads {
		inList[b.ID] = true
	}
	children := map[string][]api.Bead{}
	var roots []api.Bead
	for _, b := range beads {
		if b.ParentBeadID != "" && inList[b.ParentBeadID] {
			children[b.ParentBeadID] = append(children[b.ParentBeadID], b)
		} else {
			roots = append(roots, b)
		}
	}
	var walk func(b api.Bead, depth int)
	walk = func(b api.Bead, depth int) {
		fmt.Println(strings.Repeat("  ", depth) + line(b))
		for _, c := range children[b.ID] {
			walk(c, depth+1)
		}
	}
	for _, r := range roots {
		walk(r, 0)
	}
}

// listFilters is the set of filters a list invocation applied, for explaining
// an empty result.
type listFilters struct {
	status, since, parent string
	mine                  bool
}

// explainEmpty builds the stderr message for a list that matched nothing. It
// says which filters were applied and how the project's issues break down, so
// an empty result can be told apart from an empty project, a filter that
// excluded everything, or the wrong project. It uses only the beads already
// fetched.
func explainEmpty(beads []api.Bead, projectID string, f listFilters, now time.Time) string {
	var applied []string
	if f.status != "" {
		applied = append(applied, "status="+f.status)
	}
	if f.since != "" {
		applied = append(applied, "since="+f.since)
	}
	if f.parent != "" {
		applied = append(applied, "parent="+shortID(f.parent))
	}
	if f.mine {
		applied = append(applied, "mine")
	}

	where := "in project " + shortID(projectID)
	if len(beads) == 0 {
		return fmt.Sprintf("No issues found %s: the project has no issues.", where)
	}

	open := 0
	var newest time.Time
	for _, b := range beads {
		if statusMatches(b, "open") {
			open++
		}
		if b.UpdatedAt.After(newest) {
			newest = b.UpdatedAt.Time
		}
	}
	msg := "No issues found"
	if len(applied) > 0 {
		msg = "No issues match (" + strings.Join(applied, ", ") + ")"
	}
	msg += fmt.Sprintf(" %s: 0 of %d issues; %d open", where, len(beads), open)
	if !newest.IsZero() {
		date := newest.UTC().Format("2006-01-02")
		msg += "; most recent update " + date
		if age := output.FormatAge(newest, now); age != date {
			msg += " (" + age + ")"
		}
	}
	return msg + "."
}
