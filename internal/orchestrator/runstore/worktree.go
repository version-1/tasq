package runstore

import "context"

type Worktree struct {
	IssueID, ProjectID int64
	Path, Branch       string
}

func (s *Store) Worktree(ctx context.Context, issueID int64) (Worktree, error) {
	w := Worktree{IssueID: issueID}
	err := s.db.QueryRowContext(ctx, "SELECT project_id, path, branch FROM issue_worktrees WHERE issue_id=?", issueID).Scan(&w.ProjectID, &w.Path, &w.Branch)
	return w, err
}

func (s *Store) SaveWorktree(ctx context.Context, w Worktree) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO issue_worktrees(issue_id,project_id,path,branch) VALUES(?,?,?,?)", w.IssueID, w.ProjectID, w.Path, w.Branch)
	return err
}
