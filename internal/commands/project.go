package commands

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/devdashproject/devdash-cli/internal/api"
	"github.com/devdashproject/devdash-cli/internal/config"
	"github.com/devdashproject/devdash-cli/internal/output"
	"github.com/spf13/cobra"
)

func newProjectCmd(d *Deps) *cobra.Command {
	projectCmd := &cobra.Command{
		Use:     "project",
		Aliases: []string{"projects"},
		Short:   "Manage projects",
		Long: `Parent command for managing DevDash projects.

Subcommands let you create new projects (with --name, --repo, and
--description flags), list all projects you have access to, or delete
a project by ID. Every other devdash command operates within the scope
of a single project, so use this command group to set up and organize
your workspace.`,
	}

	createCmd := &cobra.Command{
		Use: "create", Short: "Create a new project",
		Long: `Create a new project. Pass --link to also link the current git repo to
it (same as running 'devdash link <id>' afterwards).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := d.requireAuth(); err != nil {
				return err
			}
			name, _ := cmd.Flags().GetString("name")
			if name == "" {
				return fmt.Errorf("--name is required")
			}
			body := map[string]string{"name": name}
			if repo, _ := cmd.Flags().GetString("repo"); repo != "" {
				body["githubRepo"] = repo
			}
			if desc, _ := cmd.Flags().GetString("description"); desc != "" {
				body["description"] = desc
			}
			data, err := d.Client.Post("/projects", body)
			if err != nil {
				return err
			}
			var project api.Project
			_ = json.Unmarshal(data, &project)
			fmt.Printf("Created project %s: %s\n", project.ID, project.Name)

			if link, _ := cmd.Flags().GetBool("link"); link {
				linkCmd, _, err := cmd.Root().Find([]string{"link"})
				if err != nil || linkCmd.RunE == nil {
					return fmt.Errorf("could not run link: %v", err)
				}
				fmt.Println()
				return linkCmd.RunE(linkCmd, []string{project.ID})
			}
			if root, err := gitRepoRoot(); err == nil {
				if _, statErr := os.Stat(filepath.Join(root, config.ProjectFileName)); statErr != nil {
					fmt.Printf("\nNext: link this repo to it: devdash link %s\n", shortID(project.ID))
				}
			} else {
				fmt.Printf("\nNext: run 'devdash link %s' in your repo, or pass --project=%s to commands\n", shortID(project.ID), shortID(project.ID))
			}
			return nil
		},
	}
	createCmd.Flags().String("name", "", "Project name (required)")
	createCmd.Flags().String("repo", "", "GitHub repo (owner/repo format)")
	createCmd.Flags().String("description", "", "Project description")
	createCmd.Flags().Bool("link", false, "Also link the current git repo to the new project")
	projectCmd.AddCommand(createCmd)

	listCmd := &cobra.Command{
		Use: "list", Short: "List projects",
		Long: `List projects you have access to, as "<short id>  <name> (<repo>)".

--sort=recent orders by last activity (newest first, projects with no
activity last). --q filters by name or repo substring. --long appends the
open issue count and last activity age, e.g. "12 open · active 3d ago".
Servers that predate these fields ignore the flags' extra data gracefully.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := d.requireAuth(); err != nil {
				return err
			}
			sortBy, _ := cmd.Flags().GetString("sort")
			if sortBy != "" && sortBy != "recent" {
				return fmt.Errorf("invalid --sort %q (valid: recent)", sortBy)
			}
			q, _ := cmd.Flags().GetString("q")
			long, _ := cmd.Flags().GetBool("long")
			params := url.Values{}
			if sortBy != "" {
				params.Set("sort", sortBy)
			}
			if q != "" {
				params.Set("q", q)
			}
			path := "/projects"
			if len(params) > 0 {
				path += "?" + params.Encode()
			}
			data, err := d.Client.Get(path)
			if err != nil {
				return err
			}
			var projects []api.Project
			_ = json.Unmarshal(data, &projects)
			now := time.Now()
			for _, p := range projects {
				repo := ""
				if p.GithubRepo != "" {
					repo = fmt.Sprintf(" (%s)", p.GithubRepo)
				}
				extra := ""
				if long {
					extra = projectLongSuffix(p, now)
				}
				fmt.Printf("%s  %s%s%s\n", shortID(p.ID), p.Name, repo, extra)
			}
			return nil
		},
	}
	listCmd.Flags().String("sort", "", "Sort order: recent (last activity, newest first)")
	listCmd.Flags().String("q", "", "Filter by name or repo substring")
	listCmd.Flags().Bool("long", false, "Show open issue count and last activity")
	projectCmd.AddCommand(listCmd)

	deleteCmd := &cobra.Command{
		Use: "delete <project-id>", Short: "Delete a project", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := d.requireAuth(); err != nil {
				return err
			}
			_, err := d.Client.Delete("/projects/" + args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Deleted project: %s\n", args[0])
			return nil
		},
	}
	deleteCmd.Flags().BoolP("force", "f", false, "Skip confirmation")
	projectCmd.AddCommand(deleteCmd)

	return projectCmd
}

// projectActivity renders the last-activity age, or "" when the server did
// not report one (older server, or a project with no activity).
func projectActivity(p api.Project, now time.Time) string {
	if p.LastActivityAt == nil || *p.LastActivityAt == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, *p.LastActivityAt)
	if err != nil {
		return ""
	}
	return output.FormatAge(t, now)
}

// projectLongSuffix builds the --long suffix, printing only the parts the
// server actually returned.
func projectLongSuffix(p api.Project, now time.Time) string {
	var parts []string
	if p.OpenIssueCount != nil {
		parts = append(parts, fmt.Sprintf("%d open", *p.OpenIssueCount))
	}
	if a := projectActivity(p, now); a != "" {
		parts = append(parts, "active "+a)
	}
	if len(parts) == 0 {
		return ""
	}
	return "  " + strings.Join(parts, " · ")
}
