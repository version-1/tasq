package coordinator

import (
	"context"
	"fmt"
	"slices"
)

type DeletionTracker interface {
	DeletedIssueIDs(context.Context, []int64) ([]int64, error)
}

type RuntimeDataStore interface {
	RuntimeIssueIDs(context.Context) ([]int64, error)
	DeleteConfirmedIssueData(context.Context, []int64) error
}

// Only explicit deletions authorize cleanup. Missing issues may belong to a
// different tracker or be absent from a partial response.
func DeletionReconciler(tracker DeletionTracker, store RuntimeDataStore) func(context.Context) error {
	return func(ctx context.Context) error {
		ids, err := store.RuntimeIssueIDs(ctx)
		if err != nil {
			return err
		}
		for batch := range slices.Chunk(ids, 500) {
			deleted, err := tracker.DeletedIssueIDs(ctx, batch)
			if err != nil {
				return err
			}
			for _, id := range deleted {
				if !slices.Contains(batch, id) {
					return fmt.Errorf("unexpected deleted issue ID %d", id)
				}
			}
			if len(deleted) > 0 {
				if err := store.DeleteConfirmedIssueData(ctx, deleted); err != nil {
					return err
				}
			}
		}
		return nil
	}
}
