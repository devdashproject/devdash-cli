package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/devdashproject/devdash-cli/internal/api"
	"github.com/devdashproject/devdash-cli/internal/config"
	"github.com/spf13/cobra"
)

var Version = "0.4.0"

// Deps holds shared dependencies injected into all commands.
type Deps struct {
	Cfg    *config.Config
	Client *api.Client
}

// requireAuth ensures the deps have a valid token and client.
func (d *Deps) requireAuth() error {
	if d.Cfg == nil {
		return fmt.Errorf("configuration not loaded")
	}
	if _, err := d.Cfg.RequireToken(); err != nil {
		return err
	}
	if d.Client == nil {
		d.Client = api.New(d.Cfg.APIURL, d.Cfg.Token, Version)
	}
	return nil
}

// requireProject ensures we have a project ID configured.
func (d *Deps) requireProject(cmd *cobra.Command) (string, error) {
	if err := d.requireAuth(); err != nil {
		return "", err
	}
	if p, _ := cmd.Root().PersistentFlags().GetString("project"); p != "" {
		return p, nil
	}
	return d.Cfg.RequireProjectID()
}

// noteProject tells the user (on stderr) which project a read-only command is
// about to query, when that project was chosen explicitly via --project or
// DD_PROJECT_ID rather than the repo's .devdash file. An agent that guessed a
// project can then notice a wrong guess from the output. It is silent for a
// linked repo, and the name lookup is best-effort: any failure prints just the
// short ID.
func (d *Deps) noteProject(cmd *cobra.Command, pid string) {
	source := ""
	if p, _ := cmd.Root().PersistentFlags().GetString("project"); p != "" {
		source = "--project"
	} else if d.Cfg != nil && d.Cfg.ProjectSource == config.ProjectSourceEnv {
		source = config.ProjectSourceEnv
	}
	if source == "" {
		return
	}
	label := shortID(pid)
	// List rather than GET /projects/<id>: the id may be a prefix, which only
	// the list lookup can match.
	if data, err := d.Client.Get("/projects"); err == nil {
		var projects []api.Project
		if json.Unmarshal(data, &projects) == nil {
			for _, p := range projects {
				if p.Name != "" && strings.HasPrefix(p.ID, pid) {
					label = fmt.Sprintf("%s (%s)", p.Name, shortID(p.ID))
					break
				}
			}
		}
	}
	fmt.Fprintf(os.Stderr, "Project: %s via %s\n", label, source)
}

// NewRootCmd constructs the full command tree with injected dependencies.
// In production, pass nil deps — PersistentPreRunE will load config.
// In tests, pass pre-configured deps to skip config loading.
func NewRootCmd(deps *Deps) *cobra.Command {
	if deps == nil {
		deps = &Deps{}
	}

	rootCmd := &cobra.Command{
		Use:     "devdash",
		Short:   "AI-powered task tracking for developers and agents",
		Long:    "DevDash CLI — lightweight task tracking built for AI coding agents and developer workflows.\n\nNew here? Start with: devdash help workflow   (logging in: devdash help auth)\n\nNot in a linked repo? Run devdash prime to list your projects, then pass --project=<id> to any command.\nFull issue UUIDs work from anywhere (e.g. devdash show <full-uuid>).\n\n" + helpTopicList,
		Version: Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// If deps were injected (tests), skip config loading
			if deps.Cfg != nil {
				return nil
			}

			switch cmd.Name() {
			case "version", "help":
				return nil
			}

			var err error
			deps.Cfg, err = config.Load()
			if err != nil {
				return fmt.Errorf("config error: %w", err)
			}

			if deps.Cfg.Token != "" {
				deps.Client = api.New(deps.Cfg.APIURL, deps.Cfg.Token, Version)
			}

			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.SetVersionTemplate("devdash {{.Version}}\n")

	rootCmd.PersistentFlags().String("project", "", "Override project ID (full UUID or prefix)")

	// Register all subcommands
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newReadyCmd(deps))
	rootCmd.AddCommand(newShowCmd(deps))
	rootCmd.AddCommand(newCreateCmd(deps))
	rootCmd.AddCommand(newUpdateCmd(deps))
	rootCmd.AddCommand(newCloseCmd(deps))
	rootCmd.AddCommand(newListCmd(deps))
	rootCmd.AddCommand(newMoveCmd(deps))
	rootCmd.AddCommand(newReportCmd(deps))
	rootCmd.AddCommand(newBlockedCmd(deps))
	rootCmd.AddCommand(newStaleCmd(deps))
	rootCmd.AddCommand(newStatsCmd(deps))
	rootCmd.AddCommand(newDepCmd(deps))
	rootCmd.AddCommand(newCommentCmd(deps))
	rootCmd.AddCommand(newCommentsCmd(deps))
	rootCmd.AddCommand(newSessionCmd(deps))
	rootCmd.AddCommand(newActivityCmd(deps))
	rootCmd.AddCommand(newFindCmd(deps))
	rootCmd.AddCommand(newDeleteCmd(deps))
	rootCmd.AddCommand(newJobsCmd(deps))
	rootCmd.AddCommand(newDiagnoseCmd(deps))
	rootCmd.AddCommand(newLoginCmd(deps))
	rootCmd.AddCommand(newLinkCmd(deps))

	// Keep 'init' as hidden alias for backward compatibility
	initAlias := newLinkCmd(deps)
	initAlias.Use = "init"
	initAlias.Hidden = true
	rootCmd.AddCommand(initAlias)

	rootCmd.AddCommand(newDoctorCmd(deps))
	rootCmd.AddCommand(newTeamCmd(deps))
	rootCmd.AddCommand(newPrimeCmd(deps))
	rootCmd.AddCommand(newTokenCmd(deps))
	rootCmd.AddCommand(newProjectCmd(deps))
	rootCmd.AddCommand(newAnalyzeCmd(deps))
	rootCmd.AddCommand(newDispatchCmd(deps))
	rootCmd.AddCommand(newScoreCmd(deps))
	rootCmd.AddCommand(newSyncCmd(deps))
	rootCmd.AddCommand(newImportCmd(deps))
	rootCmd.AddCommand(newAdminCmd(deps))
	rootCmd.AddCommand(newSelfUpdateCmd())
	rootCmd.AddCommand(newUninstallCmd())
	rootCmd.AddCommand(newAliasSetupCmd())
	rootCmd.AddCommand(newAgentSetupCmd(deps))
	rootCmd.AddCommand(newReconcileCmd(deps))

	registerHelpTopics(rootCmd)

	return rootCmd
}

// verbHints maps verbs agents commonly guess to the command they should use.
var verbHints = map[string]string{
	"claim":  "To start work on an issue: devdash update <id> --status=in_progress",
	"start":  "To start work on an issue: devdash update <id> --status=in_progress",
	"begin":  "To start work on an issue: devdash update <id> --status=in_progress",
	"search": "devdash has no search command; browse issues with: devdash list",
	"ls":     "To list issues: devdash list",
	"issues": "To list issues: devdash list",
	"get":    "To view an issue: devdash show <id>",
	"view":   "To view an issue: devdash show <id>",
}

// unknownCommandHint spells out the command for verbs agents commonly guess.
func unknownCommandHint(err error) string {
	msg := err.Error()
	for verb, hint := range verbHints {
		if strings.HasPrefix(msg, fmt.Sprintf("unknown command %q", verb)) {
			return hint
		}
	}
	return ""
}

// silentError makes the command exit nonzero without printing anything more,
// for commands that already reported the problem themselves.
type silentError struct{ msg string }

func (e *silentError) Error() string { return e.msg }

// Execute creates the root command and runs it.
func Execute() {
	rootCmd := NewRootCmd(nil)
	if err := rootCmd.Execute(); err != nil {
		var silent *silentError
		if !errors.As(err, &silent) {
			fmt.Fprintf(os.Stderr, "%v\n", maskSecrets(err.Error()))
			if hint := unknownCommandHint(err); hint != "" {
				fmt.Fprintln(os.Stderr, hint)
			}
		}
		os.Exit(1)
	}
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("devdash %s\n", Version)
		},
	}
}
