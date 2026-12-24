package commands

import (
	"fmt"
	"strings"

	"github.com/devdashproject/devdash-cli/internal/config"

	"github.com/spf13/cobra"
)

func registerHelpTopics(rootCmd *cobra.Command) {
	rootCmd.SetHelpCommand(&cobra.Command{
		Use:   "help [topic]",
		Short: "Help about devdash or a specific topic",
		Long:  helpTopicList,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return rootCmd.Help()
			}

			topic := args[0]
			if topic == "cross-project" {
				topic = "projects"
			}
			if text, ok := helpTopics[topic]; ok {
				fmt.Println(fillTopicPlaceholders(text))
				return nil
			}

			target, _, err := rootCmd.Find(args)
			if err == nil && target != nil {
				return target.Help()
			}

			return fmt.Errorf("unknown help topic or command: %s\n\n%s", maskSecrets(args[0]), helpTopicList)
		},
	})
}

// helpTopicList is shown by 'devdash help', 'help help', and unknown topics.
const helpTopicList = `Help topics (devdash help <topic>):
  auth            Logging in: browser, API token, DEVDASH_TOKEN
  cli             Command reference with examples
  workflow        Working through issues: claim, work, close
  close           Writing a good close summary
  pr              PR footer format for linking issues
  cross-project   Dependencies and work across projects (alias: projects)
  report          Reporting progress
Or: devdash help <command>`

// fillTopicPlaceholders substitutes the linked project's ID and frontend URL,
// so copied examples point at the right project.
func fillTopicPlaceholders(text string) string {
	projectID := "<project-id>"
	frontend := config.DefaultFrontendURL
	if cfg, err := config.Load(); err == nil {
		if cfg.ProjectID != "" {
			projectID = cfg.ProjectID
		}
		frontend = cfg.FrontendURL
	}
	return strings.NewReplacer("{{PROJECT_ID}}", projectID, "{{FRONTEND_URL}}", frontend).Replace(text)
}

var helpTopics = map[string]string{
	"auth": `# Authentication

devdash needs an API token. Pick whichever fits your environment:

## 1. Browser (interactive, default)
  devdash login                 Opens sign-in in your browser, saves the token
  devdash login --no-browser    Prints the URL instead of opening it
                                (the browser must be on this same machine:
                                it calls back to localhost)

## 2. Existing API token (headless machines, CI, coding agents)
  devdash login --token=dd_...                  Verify and save the token
  echo "$TOKEN" | devdash login --with-token    Same, read from stdin
                                                (keeps it out of shell history)

## 3. Environment variable (nothing written to disk, no login needed)
  export DEVDASH_TOKEN=dd_...

## Getting a token
  Run 'devdash token create "my laptop"' on a machine that is already
  logged in.

## Where tokens live
  DEVDASH_TOKEN wins if set; otherwise the token file at
  ~/.config/dev-dash/token (override with DD_TOKEN_FILE or DD_CONFIG_DIR).

## Check, manage, log out
  devdash doctor                         Shows token source and verifies it
  devdash token list | token revoke <id> Manage tokens
  rm ~/.config/dev-dash/token            Log out on this machine. This does NOT
                                         revoke the token; run 'token revoke' too`,
	"cli": `# DevDash CLI Reference

## Common Tasks
  Recent open work in this project:
    devdash list --status=open --sort=updated --limit=10 --dates
  Not in a linked repo (no project configured)? Find the project, then pass it:
    devdash project list --sort=recent --long
    devdash list --project=<id> --status=open --sort=updated --limit=10 --dates
  Look up one issue from any directory (full UUID, no project needed):
    devdash show <full-uuid> --pretty
  Output formats: show, find, activity, comments and token list print JSON;
    everything else is plain text. There is no --json flag.

## Issue Tracking (Core)
  ready [--since=X]                    Pending + unblocked issues sorted by priority. Excludes thoughts. Use this when you need to choose what to work on next.
  list [--status=X] [--since=X] [--sort=updated] [--limit=N] [--dates]
                                       All issues, optionally filtered. --status=open means pending+in_progress+blocked
  blocked                              Pending issues with unsatisfied dependencies
  show <id>                            Full issue detail: description, dependencies, pre-instructions, parent. Start here when the user already named the issue.
  find <uuid>                          Cross-project bead lookup (full UUID required)
  stats                                Project health: open/closed/blocked counts
  stale [--since=X]                    In-progress issues with no recent activity

  create --title="..." [flags]         Create a new issue
  update <id> [flags]                  Update an issue
  close <id> [<id>...] [flags]        Close one or more issues
  delete <id> [--force] [--cascade]   Delete issues

  dep add <issue> <depends-on>         Add a dependency
  dep remove <issue> <depends-on>      Remove a dependency
  comment <id> --body="..."            Add a comment
  comments <id>                        List comments
  activity [<id>]                      View activity log

  team                                 List team members
  prime                                Output agent workflow context
  report <id> --status=X [flags]      Report agent progress (optional, see: help report)

## Setup & Utility
  login [--no-browser]                 Authenticate
  link                                 Link current repo to a devdash project
  doctor                               Check configuration
  version                              Print version
  self-update                          Update devdash to the latest version
  uninstall [--dry-run]               Remove devdash and its configuration
  agent-setup [--agent=X] [--force]   Configure agent instructions for this repo
  alias-setup                          Add 'dd' alias to your shell RC file

## Project Management
  project create --name="..." [flags] Create a new project (--repo, --description)
  project list [--sort=recent] [--q=X] [--long]
                                       List projects (--long adds open count and last activity)
  project delete <project-id>         Delete a project

## Token Management
  token create <name>                  Create a new API token
  token list                           List API tokens
  token revoke <id>                    Revoke an API token

## Execution & Automation (paid plan)
  dispatch <id> [--priority] [--worker]   Queue an issue for execution as a job
  jobs [--bead=X]                         List recent jobs
  jobs show <id>                          Job details (JSON)
  jobs log <id> [--tail=N]               Job output log
  jobs failures [--bead=X]               Recent failed jobs
  analyze <id>                            Trigger sandbox analysis for an issue
  diagnose <id>                           Investigate: status, job history, failures
  score [<id>]                            Score beads for automability
  reconcile-tasks [--auto-fix] [--json]  Audit and fix backlog inconsistencies

## Integration (WIP — being reworked)
  sync                                 Trigger full GitHub reconciliation
  import <issue-number> | --all       Import GitHub issues (--state=open|all)

## ID Formats
  Full UUID:    27bf66bd-945f-4714-93fd-0c3322b720f4  (works with no project configured)
  Short prefix: 27bf (any unique prefix; resolved in the current project)
  Local ID:     dev-dash-42 (project-scoped)

## --since Format
  Nh          N hours (e.g., 24h)
  Nd          N days (e.g., 7d)
  Nw          N weeks (e.g., 2w)
  YYYY-MM-DD  Exact date

## Priority
  0=critical, 1=high, 2=medium (default), 3=low, 4=backlog

## Examples

  # Mark an issue as in-progress
  devdash update abc123 --status=in_progress

  # Close with summary and commit
  devdash close abc123 --summary="Added projectId to request bodies" --commit=$(git rev-parse HEAD)

  # Batch close multiple issues
  devdash close abc123 def456 --summary="Shipped both fixes"

  # Create a child issue under a parent
  devdash create --title="Fix API validation" --parent=abc123

  # Report progress (optional — for monitored workflows)
  devdash report abc123 --status=code_complete --summary="Tests passing"`,

	"workflow": `# DevDash Workflow Guide

## Starting Work
  devdash ready                             See what's available
  devdash show <id> --pretty                Read the issue (drop --pretty for JSON)
  devdash update <id> --status=in_progress  Mark as started

## Completing Work
  git add <files>
  git commit -m "message"
  git push
  devdash close <id> --summary="..." --commit=$(git rev-parse HEAD)

  Git operations MUST succeed before closing. Never close before push.

## The Minimum Per Task
  Two devdash calls are enough: update --status=in_progress to start,
  close --summary --commit when the work is committed/pushed.
  comment and report are optional.

## Where Your Notes Go
  close --summary   The permanent record: what changed, why, decisions and
                    follow-ups. Reviewers read this first; make it complete.
  comment           Notes worth keeping while work is underway (a decision,
                    a blocker, a hand-off). Optional.
  report            Machine-readable progress for dashboards and stale-work
                    detection (code_complete, committed, pushed, error).
                    Optional; skip it if you close promptly.

## When to Create Issues
  - Before writing ANY code (issue-first rule)
  - One issue per commit
  - When scope expands mid-task, create a new issue
  - For multi-step plans: one parent + child issues per step
  - Even spikes/investigations deserve an issue

## Decomposition Patterns
  - Parent/child: "parts of a whole" (--parent=<id>)
  - Dependencies: "X must happen before Y" (dep add)
  - Prefer parent/child for breakdown, dependencies for ordering

## Before Starting Work
  Always run devdash show <id> and check:
  - parentBeadId: understand the larger goal
  - blockedBy/blocks: understand ordering constraints
  - preInstructions: agent-specific context

## Automatic Behavior (done by the server)
  - Starting an issue (--status=in_progress) assigns it to you and adds
    a system comment. If its parent is pending, the parent moves to
    in_progress too.
  - Adding a dependency (dep add) sets the issue to "blocked"; it returns
    to "pending" when everything it depends on is completed.
  - When the last open child of a parent closes, the parent closes
    automatically with no summary. close tells you when this happens;
    add an overall summary with: devdash close <parent> --summary="..."
  - Closing an already-closed issue replaces its summary, commit and PR.
  - ready skips parents that still have open children: work the children.

## close_gate (.devdash)
  Written by link. "push" (default) means close after git push; "commit"
  means close after git commit (e.g. repos with no remote). It shapes the
  agent instructions from prime and agent-setup; the CLI does not block
  closing either way.`,

	"close": `# Close Summary Guide

Close summaries are institutional memory. Future agents and humans will
read them to understand what happened.

## What to Include
  - What changed (files, functions, behavior)
  - Why (the motivation, not just "fixed the bug")
  - Decisions made and alternatives considered
  - Surprises or gotchas discovered
  - Follow-up work needed

## Examples

  Good: "Added cursor-based pagination to FetchAll. Chose generic approach
  with type parameter to avoid duplication. API returns plain arrays for
  some endpoints — added fallback unmarshaling."

  Bad: "Done"
  Bad: "Fixed the issue"
  Bad: "Implemented as described"

## Metadata
  --summary="..."        What changed and why
  --commit=SHA           Git commit SHA
  --pr=URL               Pull request URL (if applicable)`,

	"pr": "# Pull Request Format\n\n## DevDash Footer\nEvery PR should include a DevDash footer section:\n\n  ## DevDash\n  Project: `{{PROJECT_ID}}`\n  Issues:\n  - [<issue-id>]({{FRONTEND_URL}}/issue/<issue-id>)\n\nReplace <issue-id> with the full UUID of each devdash issue.\nIf the PR addresses multiple issues, list each on its own line.",

	"projects": `# Cross-Project Work

## Targeting a Different Project
  DD_PROJECT_ID=<full-uuid> devdash <command>

## Using a Full UUID Without a Project
  show, comment, comments, update, close, delete, report and dep add/remove
  accept a full UUID from any directory, with no .devdash, DD_PROJECT_ID or
  --project. No projectId is sent; the server checks your permission against
  the issue's own project.
    devdash show <full-uuid>
    devdash comment <full-uuid> "note"
    devdash close <full-uuid> --summary="..."
  Short prefixes and local IDs are only unique within one project, so they
  still use the current project. (Older servers that still require a project:
  the CLI looks the issue's project up first and retries.)

## Finding Beads Across Projects
  devdash find <full-uuid>

  Returns bead with project context (projectId, projectName).
  Requires full UUID — prefix lookup only works within a project.

## Cross-Project Dependencies
  Dependencies work across projects. The blocker bead is resolved globally
  (not project-scoped), so you can link issues from different projects.

  Use full UUIDs for cross-project bead references:
    devdash dep add <issue-uuid> <blocker-uuid-from-other-project>

  The server verifies you have access to both projects, and rejects
  dependency cycles that span projects. After "dep add" the CLI names the
  blocker's project when it differs from the issue's.

## Seeing Foreign Blockers
  devdash show <id> --pretty   Project, description, parent, children, and
                               blockers; a blocker in another project is shown
                               "(project: <name>)", one you cannot access as
                               "(no access)", and an empty relation as "none".
  devdash blocked              Foreign blockers are labelled with their project.
  devdash ready                A blocker finished in another project no longer
                               blocks, and is noted with its project.

## When an ID is Not Found
  The server's hint is printed with the error: what it searched, whether the
  bead exists in another project you can access (with that project's name),
  and candidate matches for an ambiguous or too-short prefix. Retry with the
  full UUID.`,

	"report": `# Progress Reporting (Optional)

The report command is NOT part of the default workflow. The core workflow is:
  create → update --status=in_progress → [work] → close

Report exists for clients that want granular, real-time progress tracking —
dashboards, CI bots, multi-agent orchestrators, or any system polling for
intermediate status between "in progress" and "closed".

## When to Use Report
  - A monitoring dashboard is watching issue progress
  - Multiple agents coordinate and need to signal milestones to each other
  - Long-running tasks where a human or system needs visibility before completion
  - Error reporting when work is abandoned mid-task

  If none of these apply, you don't need report. Just close the issue when done.

## Status Values
  code_complete   Code written, ready for commit
  committed       Git commit created
  pushed          Pushed to remote
  error           Something went wrong

## Usage
  devdash report <id> --status=code_complete --summary="..."
  devdash report <id> --status=committed --commit=$(git rev-parse HEAD)
  devdash report <id> --status=pushed --branch=$(git branch --show-current)
  devdash report <id> --status=error --error="description"

  Report is fire-and-forget — if it fails, nothing breaks.

## For Client Developers
  Report statuses are available in the API for any client to consume.
  Clients that want agents to report should include reporting instructions
  in their agent context (e.g., via prime output or custom agent prompts).
  The default prime output does not include reporting instructions.`,
}
