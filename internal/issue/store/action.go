package store

import (
	"context"
	"database/sql"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

func (s *Store) ApplyAction(ctx context.Context, id int64, action entity.IssueAction, report entity.FailureReport) (entity.Issue, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.Issue{}, err
	}
	defer tx.Rollback()
	current, err := issueByIDTx(ctx, tx, id)
	if err != nil {
		return entity.Issue{}, err
	}
	if action == entity.ReportFailure {
		err = reportFailureTx(ctx, tx, current, report)
	} else {
		var status entity.Status
		status, err = action.Transition(current.Status)
		if err == nil {
			err = updateIssueTx(ctx, tx, current, entity.UpdateIssueInput{Status: &status})
		}
	}
	if err != nil {
		return entity.Issue{}, err
	}
	if err = tx.Commit(); err != nil {
		return entity.Issue{}, err
	}
	return s.Issue(ctx, id)
}

func reportFailureTx(ctx context.Context, tx *sql.Tx, current entity.Issue, report entity.FailureReport) error {
	if err := report.Validate(); err != nil {
		return err
	}
	// Remember ignored reports too, so a retry cannot block a reopened issue.
	result, err := tx.ExecContext(ctx, `INSERT INTO issue_failure_reports(issue_id,operation_id) VALUES (?,?) ON CONFLICT DO NOTHING`, current.ID, report.OperationID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		return err
	}
	input, apply := report.Update(current)
	if !apply {
		return nil
	}
	if err := updateIssueTx(ctx, tx, current, input); err != nil {
		return err
	}
	comment := report.Comment(current)
	_, err = tx.ExecContext(ctx, `INSERT INTO comments(issue_id,author,type,body,details,created_at) VALUES (?,?,?,?,?,?)`, current.ID, comment.Author, comment.Type, comment.Body, comment.Details, nowString())
	return err
}
