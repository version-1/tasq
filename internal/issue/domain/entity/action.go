package entity

import (
	"errors"
	"strings"
)

type IssueAction string

const (
	Start         IssueAction = "start"
	SubmitReview  IssueAction = "submit-review"
	Approve       IssueAction = "approve"
	Reopen        IssueAction = "reopen"
	ReportFailure IssueAction = "report-failure"
)

var ErrActionConflict = errors.New("action unavailable in current issue status")
var ErrInvalidAction = errors.New("invalid issue action or input")

type FailureReport struct {
	OperationID string `json:"operation_id"`
	Reason      string `json:"reason"`
	MergeURL    string `json:"merge_url,omitempty"`
}

var transitions = map[IssueAction]map[Status]Status{
	Start:        {StatusReady: StatusInProgress, StatusBlocked: StatusInProgress},
	SubmitReview: {StatusInProgress: StatusReview},
	Approve:      {StatusReview: StatusDone},
	Reopen:       {StatusBlocked: StatusReady, StatusFailed: StatusReady, StatusCancelled: StatusReady, StatusDone: StatusReady, StatusReview: StatusReady},
}

func (a IssueAction) Transition(from Status) (Status, error) {
	rules, ok := transitions[a]
	if !ok {
		return "", ErrInvalidAction
	}
	to, ok := rules[from]
	if !ok {
		return "", ErrActionConflict
	}
	return to, nil
}

func (f FailureReport) Validate() error {
	if strings.TrimSpace(f.OperationID) == "" || len(f.OperationID) > 256 || strings.TrimSpace(f.Reason) == "" || (f.MergeURL != "" && !IsGitHubPullRequest(f.MergeURL)) {
		return ErrInvalidAction
	}
	return nil
}

// A delivered merge instruction has already cleared its reservation.
func (f FailureReport) Update(issue Issue) (UpdateIssueInput, bool) {
	blocked := StatusBlocked
	input := UpdateIssueInput{Status: &blocked}
	if f.MergeURL != "" {
		off := false
		input.AutoOK = &off
		return input, issue.Status == StatusReview && (issue.AutoMergeURL == "" || issue.AutoMergeURL == f.MergeURL)
	}
	return input, issue.Status == StatusReady || issue.Status == StatusInProgress
}
