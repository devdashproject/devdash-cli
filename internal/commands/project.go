package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/devdashproject/devdash-cli/internal/api"
	"github.com/devdashproject/devdash-cli/internal/config"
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

	projectCmd.AddCommand(&cobra.Command{
		Use: "list", Short: "List projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := d.requireAuth(); err != nil {
				return err
			}
			data, err := d.Client.Get("/projects")
			if err != nil {
				return err
			}
			var projects []api.Project
			_ = json.Unmarshal(data, &projects)
			for _, p := range projects {
				repo := ""
				if p.GithubRepo != "" {
					repo = fmt.Sprintf(" (%s)", p.GithubRepo)
				}
				fmt.Printf("%s  %s%s\n", shortID(p.ID), p.Name, repo)
			}
			return nil
		},
	})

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
