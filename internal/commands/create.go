package commands

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/devdashproject/devdash-cli/internal/api"
	"github.com/devdashproject/devdash-cli/internal/resolve"
	"github.com/spf13/cobra"
)

func newCreateCmd(d *Deps) *cobra.Command {
	cmd := &cobra.Command{
		Use:        "create",
		Short:      "Create a new issue",
		SuggestFor: []string{"new", "add"},
		Long: `Create a new issue in the current project.

Requires --title (or its synonym --subject). Optionally set the type (task, bug, feature,
enhancement, thought, chore, epic), priority (0=critical through 4=backlog),
description, parent issue, due date, time estimate, and sort order.

The new issue is created in "pending" status. Use "devdash update"
to mark it in_progress when you begin work.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			subject, _ := cmd.Flags().GetString("subject")
			title, _ := cmd.Flags().GetString("title")

			if subject == "" && title == "" {
				return fmt.Errorf("--subject or --title is required")
			}

			// Prefer --subject, fall back to --title for backwards compatibility
			if subject == "" {
				subject = title
			}

			if strings.HasPrefix(subject, "-") {
				return fmt.Errorf("subject cannot start with '-': %s\nUse --subject=\"...\" for subjects that might look like flags", subject)
			}

			pid, err := d.requireProject(cmd)
			if err != nil {
				return err
			}

			description, _ := cmd.Flags().GetString("description")
			beadType, _ := cmd.Flags().GetString("type")
			priority, _ := cmd.Flags().GetInt("priority")
			parent, _ := cmd.Flags().GetString("parent")
			due, _ := cmd.Flags().GetString("due")
			estimate, _ := cmd.Flags().GetInt("estimate")

			req := api.CreateBeadRequest{
				ProjectID:   pid,
				Subject:     subject,
				Description: description,
				BeadType:    beadType,
				Priority:    &priority,
			}

			if parent != "" {
				parentUUID, err := resolve.IDWithFetch(parent, d.Client, pid)
				if err != nil {
					return fmt.Errorf("failed to resolve parent ID: %w", err)
				}
				req.ParentBeadID = parentUUID
			}

			if due != "" {
				req.DueDate = due
			}

			if cmd.Flags().Changed("estimate") {
				req.EstimatedMinutes = &estimate
			}

			if cmd.Flags().Changed("sort-order") {
				v, _ := cmd.Flags().GetInt("sort-order")
				req.SortOrder = &v
			}

			data, err := d.Client.Post("/beads", req)
			if err != nil {
				return err
			}

			var bead api.Bead
			if err := json.Unmarshal(data, &bead); err != nil {
				return fmt.Errorf("failed to parse response: %w", err)
			}

			fmt.Printf("Created: %s - %s\n", bead.ID, bead.Subject)
			warnIfParentCompleted(d, pid, req.ParentBeadID)
			var resp struct {
				Warnings []string `json:"warnings"`
			}
			if json.Unmarshal(data, &resp) == nil {
				for _, w := range resp.Warnings {
					fmt.Printf("Warning: %s\n", w)
				}
			}
			return nil
		},
	}
	cmd.Flags().String("title", "", "Issue title (required; same as --subject)")
	cmd.Flags().String("subject", "", "Same as --title")
	cmd.Flags().String("description", "", "Issue description")
	cmd.Flags().String("type", "task", "Issue type: task, bug, feature, enhancement, thought, chore, epic")
	cmd.Flags().Int("priority", 2, "Priority: 0=critical, 1=high, 2=medium, 3=low, 4=backlog")
	cmd.Flags().String("parent", "", "Parent bead ID")
	cmd.Flags().String("due", "", "Due date (YYYY-MM-DD)")
	cmd.Flags().Int("estimate", 0, "Estimated minutes")
	cmd.Flags().Int("sort-order", 0, "Display order among sibling tasks (0-based integer)")
	return cmd
}
