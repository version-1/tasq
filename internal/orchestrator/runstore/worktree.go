package runstore

import "context"

type Worktree struct {
	IssueID, ProjectID int64
	Path, Branch       string
	CreationPending    bool
}

func (s *Store) Worktree(ctx context.Context, issueID int64) (Worktree, error) {
	w := Worktree{IssueID: issueID}
	err := s.db.QueryRowContext(ctx, "SELECT project_id, path, branch, creation_pending FROM issue_worktrees WHERE issue_id=?", issueID).Scan(&w.ProjectID, &w.Path, &w.Branch, &w.CreationPending)
	return w, err
}

func (s *Store) SaveWorktree(ctx context.Context, w Worktree) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO issue_worktrees(issue_id,project_id,path,branch,creation_pending) VALUES(?,?,?,?,?)", w.IssueID, w.ProjectID, w.Path, w.Branch, w.CreationPending)
	return err
}

func (s *Store) SetCreationPending(ctx context.Context, id int64, pending bool) error {
	_, err := s.db.ExecContext(ctx, "UPDATE issue_worktrees SET creation_pending=? WHERE issue_id=?", pending, id)
	return err
}

func (s *Store) Worktrees(ctx context.Context) ([]Worktree, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT issue_id,project_id,path,branch,creation_pending FROM issue_worktrees")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Worktree
	for rows.Next() {
		var w Worktree
		if err := rows.Scan(&w.IssueID, &w.ProjectID, &w.Path, &w.Branch, &w.CreationPending); err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, rows.Err()
}
