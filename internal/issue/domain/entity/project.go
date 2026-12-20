package entity

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

type ProjectStatus string
type ProjectOperation string

const (
	ProjectPending  ProjectStatus    = "pending"
	ProjectCloning  ProjectStatus    = "cloning"
	ProjectReady    ProjectStatus    = "ready"
	ProjectFailed   ProjectStatus    = "failed"
	ProjectArchived ProjectStatus    = "archived"
	ProjectDeleting ProjectStatus    = "deleting"
	OpClone         ProjectOperation = "clone"
	OpSync          ProjectOperation = "sync"
	OpPurge         ProjectOperation = "purge"
)

var scpRemote = regexp.MustCompile(`^([a-zA-Z0-9_][a-zA-Z0-9_.-]*@)?[a-zA-Z0-9][a-zA-Z0-9.-]*:[a-zA-Z0-9_~./-]+$`)

func validRemote(remote string) bool {
	if strings.ContainsAny(remote, " \r\n\t?#\\") {
		return false
	}
	if !strings.Contains(remote, "://") {
		return scpRemote.MatchString(remote) && !strings.HasPrefix(remote, "file:") && !strings.Contains(remote, ":/")
	}
	u, err := url.Parse(remote)
	if err != nil || u.Hostname() == "" || strings.Trim(u.Path, "/") == "" {
		return false
	}
	_, password := u.User.Password()
	return (u.Scheme == "https" && u.User == nil) || (u.Scheme == "ssh" && !password)
}

func ValidBase(base string) bool {
	if base == "" {
		return true
	}
	if strings.HasPrefix(base, "-") || base == "@" || strings.ContainsAny(base, " ~^:?*[\\") || strings.Contains(base, "..") || strings.Contains(base, "@{") || strings.HasSuffix(base, ".") {
		return false
	}
	for _, r := range base {
		if r < 32 || r == 127 {
			return false
		}
	}
	for part := range strings.SplitSeq(base, "/") {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

// Git may echo a remote with embedded user information or query tokens.
// Keep the diagnostic without exposing the URL to project readers.
var diagnosticURL = regexp.MustCompile(`(?i)(https?|ssh)://[^\s]+`)
var diagnosticSecret = regexp.MustCompile(`(?i)-----BEGIN [A-Z ]*PRIVATE KEY-----|authorization\s*:|(?:token|password)\s*[:=]`)

func projectFailureReason(raw string) string {
	reason := strings.TrimSpace(raw)
	if diagnosticSecret.MatchString(reason) {
		return "Project operation failed (sensitive details omitted)"
	}
	return diagnosticURL.ReplaceAllString(reason, "[remote]")
}

var ErrProjectTransition = errors.New("invalid or stale project operation")

type ProjectAction struct {
	Action        string `json:"action"`
	Revision      int64  `json:"revision"`
	FailureReason string `json:"failureReason,omitempty"`
}

// ApplyAction computes a new snapshot. Revision identifies the specific request,
// including retries which revisit the same state.
func (p Project) ApplyAction(a ProjectAction) (Project, error) {
	reason := projectFailureReason(a.FailureReason)
	if p.Remote == "" || p.Revision != a.Revision || (a.Action == "fail") != (reason != "") {
		return Project{}, ErrProjectTransition
	}
	switch {
	case a.Action == "claim" && p.Operation != "" && !p.Claimed:
		p.Claimed = true
		switch p.Operation {
		case OpClone:
			p.Status = ProjectCloning
		case OpPurge:
			p.Status = ProjectDeleting
		}
	case a.Action == "complete" && p.Claimed && p.Operation != OpPurge:
		p.Status, p.Operation, p.Claimed = ProjectReady, "", false
	case a.Action == "fail" && (p.Claimed || p.Operation == OpPurge):
		switch p.Operation {
		case OpClone:
			p.Status = ProjectFailed
		case OpPurge:
			p.Status = ProjectArchived
		}
		p.Operation, p.Claimed = "", false
	case a.Action == "retry" && p.Status == ProjectFailed,
		a.Action == "restore" && p.Status == ProjectArchived && p.Operation == "":
		p.Status, p.Operation = ProjectPending, OpClone
	case a.Action == "sync" && p.Status == ProjectReady && p.Operation == "":
		p.Operation = OpSync
	case a.Action == "archive" && !p.Claimed && (p.Status == ProjectPending || p.Status == ProjectFailed || p.Status == ProjectReady):
		p.Status, p.Operation = ProjectArchived, ""
	case a.Action == "purge" && p.Status == ProjectArchived && p.Operation == "":
		p.Operation = OpPurge
	default:
		return Project{}, ErrProjectTransition
	}
	p.FailureReason = reason
	p.Revision++
	return p, nil
}
