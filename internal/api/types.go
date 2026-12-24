package api

import (
	"encoding/json"
	"strings"
	"time"
)

// FlexTime handles multiple date formats from the API.
type FlexTime struct {
	time.Time
}

func (ft *FlexTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		return nil
	}

	// Try RFC3339 first, then space-separated format
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05Z",
		"2006-01-02 15:04:05.000Z",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			ft.Time = t
			return nil
		}
	}

	// Last resort: replace space with T and try again
	normalized := strings.Replace(s, " ", "T", 1)
	t, err := time.Parse(time.RFC3339, normalized)
	if err != nil {
		return err
	}
	ft.Time = t
	return nil
}

// Bead represents a devdash issue/task.
type Bead struct {
	ID           string `json:"id"`
	LocalBeadID  string `json:"localBeadId,omitempty"`
	ProjectID    string `json:"projectId,omitempty"`
	ProjectName  string `json:"projectName,omitempty"`
	Subject      string `json:"subject"`
	Description  string `json:"description,omitempty"`
	Status       string `json:"status"`
	Priority     int    `json:"priority"`
	BeadType     string `json:"beadType"`
	AssignedTo   string `json:"assignedTo,omitempty"`
	ParentBeadID string `json:"parentBeadId,omitempty"`

	BlockedBy []string `json:"blockedBy,omitempty"`
	Blocks    []string `json:"blocks,omitempty"`

	PreInstructions  string            `json:"preInstructions,omitempty"`
	CompletionResult *CompletionResult `json:"completionResult,omitempty"`
	BurnIntelligence *BurnIntelligence `json:"burnIntelligence,omitempty"`

	DueDate          string `json:"dueDate,omitempty"`
	EstimatedMinutes int    `json:"estimatedMinutes,omitempty"`
	SortOrder        *int   `json:"sortOrder,omitempty"`
	StaleSince       string `json:"staleSince,omitempty"`
	StaleMinutes     int    `json:"staleMinutes,omitempty"`

	// Enriched fields from GET /beads/:id
	Children         []BeadSummary `json:"children,omitempty"`
	Siblings         []BeadSummary `json:"siblings,omitempty"`
	Comments         []BeadComment `json:"comments,omitempty"`
	Parent           *BeadSummary  `json:"parent,omitempty"`
	Project          *ProjectRef   `json:"project,omitempty"`
	BlockedByDetails []BeadSummary `json:"blockedByDetails,omitempty"`
	BlocksDetails    []BeadSummary `json:"blocksDetails,omitempty"`
	RecentJobs       []JobSummary  `json:"recentJobs,omitempty"`

	CreatedAt FlexTime `json:"createdAt"`
	UpdatedAt FlexTime `json:"updatedAt"`
}

// ProjectRef is the {id, name} project reference on GET /beads/:id.
type ProjectRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// BeadSummary is a lightweight reference to a related issue. Blocker entries
// from newer servers also carry the blocker's project; Inaccessible marks a
// blocker in a project the caller cannot see (its subject is redacted).
type BeadSummary struct {
	ID           string `json:"id"`
	Subject      string `json:"subject"`
	Status       string `json:"status"`
	BeadType     string `json:"beadType,omitempty"`
	Priority     int    `json:"priority"`
	ProjectID    string `json:"projectId,omitempty"`
	ProjectName  string `json:"projectName,omitempty"`
	Inaccessible bool   `json:"inaccessible,omitempty"`
}

// BeadComment is a comment on an issue.
type BeadComment struct {
	ID         string `json:"id"`
	Content    string `json:"content"`
	AuthorID   string `json:"authorId,omitempty"`
	AuthorType string `json:"authorType,omitempty"`
	CreatedAt  string `json:"createdAt"`
}

// JobSummary is a lightweight reference to an agent job.
type JobSummary struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	JobType     string `json:"jobType,omitempty"`
	Error       string `json:"error,omitempty"`
	StartedAt   string `json:"startedAt,omitempty"`
	CompletedAt string `json:"completedAt,omitempty"`
}

// CompletionResult holds metadata from closing an issue. Field names match the
// server and web UI (prUrl, commitSha).
type CompletionResult struct {
	Summary   string `json:"summary,omitempty"`
	PRURL     string `json:"prUrl,omitempty"`
	CommitSHA string `json:"commitSha,omitempty"`
}

// UnmarshalJSON also accepts the legacy "pr"/"commit" keys that older CLI
// versions wrote, so existing completion results still decode.
func (c *CompletionResult) UnmarshalJSON(data []byte) error {
	var raw struct {
		Summary   string `json:"summary"`
		PRURL     string `json:"prUrl"`
		CommitSHA string `json:"commitSha"`
		PR        string `json:"pr"`
		Commit    string `json:"commit"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	c.Summary = raw.Summary
	c.PRURL = firstNonEmpty(raw.PRURL, raw.PR)
	c.CommitSHA = firstNonEmpty(raw.CommitSHA, raw.Commit)
	return nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// BurnIntelligence holds scoring data.
type BurnIntelligence struct {
	ComplexityScore   int      `json:"complexityScore"`
	AutomabilityScore int      `json:"automabilityScore"`
	AutomabilityGrade string   `json:"automabilityGrade"`
	Factors           []string `json:"factors,omitempty"`
	ScoredAt          string   `json:"scoredAt,omitempty"`
}

// Project represents a devdash project.
type Project struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	GithubRepo  string `json:"githubRepo,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
	// LastActivityAt (newest bead update) and OpenIssueCount are returned by
	// GET /projects on servers with server PR #759. Pointers distinguish
	// "server omitted it" or null (nil) from a real zero value.
	LastActivityAt *string `json:"lastActivityAt,omitempty"`
	OpenIssueCount *int    `json:"openIssueCount,omitempty"`
}

// Job represents an async job.
type Job struct {
	ID              string           `json:"id"`
	BeadID          string           `json:"beadId,omitempty"`
	ProjectID       string           `json:"projectId,omitempty"`
	Status          string           `json:"status"`
	WorkerType      string           `json:"workerType,omitempty"`
	Prompt          string           `json:"prompt,omitempty"`
	OutputLog       string           `json:"output_log,omitempty"`
	Error           string           `json:"error,omitempty"`
	FailureAnalysis *FailureAnalysis `json:"failureAnalysis,omitempty"`
	Result          interface{}      `json:"result,omitempty"`
	CreatedAt       string           `json:"createdAt,omitempty"`
	StartedAt       string           `json:"startedAt,omitempty"`
	CompletedAt     string           `json:"completedAt,omitempty"`
}

// FailureAnalysis holds diagnostic info for failed jobs.
type FailureAnalysis struct {
	Summary    string `json:"summary,omitempty"`
	RootCause  string `json:"rootCause,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

// TeamMember represents a project member.
type TeamMember struct {
	Name     string `json:"name,omitempty"`
	Username string `json:"username,omitempty"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Status   string `json:"status,omitempty"`
}

// CreateBeadRequest is the body for POST /beads.
type CreateBeadRequest struct {
	ProjectID        string `json:"projectId"`
	Subject          string `json:"subject"`
	Description      string `json:"description,omitempty"`
	BeadType         string `json:"beadType,omitempty"`
	Priority         *int   `json:"priority,omitempty"`
	ParentBeadID     string `json:"parentBeadId,omitempty"`
	DueDate          string `json:"dueDate,omitempty"`
	EstimatedMinutes *int   `json:"estimatedMinutes,omitempty"`
	SortOrder        *int   `json:"sortOrder,omitempty"`
}

// UpdateBeadRequest is the body for PATCH /beads/{id}.
type UpdateBeadRequest struct {
	ProjectID        string          `json:"projectId,omitempty"`
	Subject          *string         `json:"subject,omitempty"`
	Description      *string         `json:"description,omitempty"`
	Status           *string         `json:"status,omitempty"`
	Priority         *int            `json:"priority,omitempty"`
	AssignedTo       *string         `json:"assignedTo,omitempty"`
	ParentBeadID     *string         `json:"parentBeadId,omitempty"`
	PreInstructions  *string         `json:"preInstructions,omitempty"`
	DueDate          *string         `json:"dueDate,omitempty"`
	EstimatedMinutes *int            `json:"estimatedMinutes,omitempty"`
	SortOrder        json.RawMessage `json:"sortOrder,omitempty"`
}

// CloseBeadRequest is the body for closing a single bead.
type CloseBeadRequest struct {
	ProjectID        string            `json:"projectId,omitempty"`
	Status           string            `json:"status"`
	CompletionResult *CompletionResult `json:"completionResult,omitempty"`
}

// MoveBeadRequest is the body for POST /beads/{id}/move.
type MoveBeadRequest struct {
	ProjectID       string `json:"projectId"`
	TargetProjectID string `json:"targetProjectId"`
}

// BulkCloseRequest is the body for POST /beads/bulk/close.
type BulkCloseRequest struct {
	ProjectID string          `json:"projectId,omitempty"`
	Beads     []BulkCloseItem `json:"beads"`
}

// BulkCloseItem is a single bead in a bulk close. The server expects completion
// fields flat on each item, not nested in a completionResult object.
type BulkCloseItem struct {
	ID        string `json:"id"`
	Summary   string `json:"summary,omitempty"`
	CommitSHA string `json:"commitSha,omitempty"`
	PRURL     string `json:"prUrl,omitempty"`
}

// ReportRequest is the body for POST /beads/{id}/report.
type ReportRequest struct {
	ProjectID    string `json:"projectId,omitempty"`
	Status       string `json:"status"`
	Summary      string `json:"summary,omitempty"`
	FilesChanged *int   `json:"filesChanged,omitempty"`
	Branch       string `json:"branch,omitempty"`
	CommitSha    string `json:"commitSha,omitempty"`
	Error        string `json:"error,omitempty"`
}

// AddDependencyRequest is the body for POST /beads/{id}/dependencies.
type AddDependencyRequest struct {
	ProjectID string `json:"projectId,omitempty"`
	BlockedBy string `json:"blockedBy"`
}

// CommentRequest is the body for POST /beads/{id}/comments.
type CommentRequest struct {
	ProjectID string `json:"projectId,omitempty"`
	Content   string `json:"content"`
}

// CurrentUser represents the response from GET /auth/me.
type CurrentUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}
