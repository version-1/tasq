package store

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"pgregory.net/rapid"
)

func TestPropertyDependencyReplacement(t *testing.T) {
	ctx := t.Context()
	store, err := OpenMigrated(ctx, filepath.Join(t.TempDir(), "dependencies.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	project := createTestProject(t, store, "DAG")
	var ids []int64
	for i := range 9 {
		issue := createStoreIssue(t, store, project.ID, fmt.Sprint(i), entity.StatusBacklog, entity.PriorityNormal)
		ids = append(ids, issue.ID)
	}
	// The first four nodes form a chain into the pivot. The rest are independent.
	const pivot = 4
	for i := range pivot {
		if err := store.SetDependencyIDs(ctx, ids[i], []int64{ids[i+1]}); err != nil {
			t.Fatal(err)
		}
	}
	rapid.Check(t, func(t *rapid.T) {
		want := rapid.SliceOfDistinct(rapid.SampledFrom(ids[pivot+1:]), rapid.ID[int64]).Draw(t, "dependencies")
		if err := store.SetDependencyIDs(ctx, ids[pivot], want); err != nil {
			t.Fatal(err)
		}
		ancestor := rapid.SampledFrom(ids[:pivot+1]).Draw(t, "cycle target")
		err := store.SetDependencyIDs(ctx, ids[pivot], []int64{ancestor})
		var cycle DependencyCycleError
		if !errors.As(err, &cycle) {
			t.Fatalf("expected cycle, got %v", err)
		}
		got, err := store.DependencyIDs(ctx, ids[pivot])
		slices.Sort(want)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("dependencies after rejected replacement = %v, %v, want %v", got, err, want)
		}
	})
}
