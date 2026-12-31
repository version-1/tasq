package entity

import (
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestPropertyIssueTitle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		length := rapid.SampledFrom([]int{0, 1, 499, 500, 501}).Draw(t, "length")
		title := strings.Repeat(string(rapid.Rune().Draw(t, "character")), length)
		created, createErr := NormalizeCreate(CreateIssueInput{ProjectID: 1, Title: title})
		_, updateErr := NormalizeUpdateIssue(UpdateIssueInput{Title: &title})
		valid := length >= 1 && length <= 500
		if (createErr == nil) != valid || (updateErr == nil) != valid {
			t.Fatalf("length %d: create %v, update %v", length, createErr, updateErr)
		}
		if valid && (created.Title != title || created.Status != StatusBacklog || created.Priority != PriorityNormal) {
			t.Fatalf("unexpected normalized issue: %+v", created)
		}
	})
}

func TestPropertyDependencyIDs(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ids := rapid.SliceOfN(rapid.Int64Range(-1, 20), 0, 16).Draw(t, "ids")
		sorted := slices.Clone(ids)
		slices.Sort(sorted)
		valid := len(ids) == 0 || sorted[0] > 0 && len(slices.Compact(sorted)) == len(ids)
		_, createErr := NormalizeCreate(CreateIssueInput{ProjectID: 1, Title: "issue", DependencyIDs: ids})
		_, updateErr := NormalizeUpdateIssue(UpdateIssueInput{DependencyIDs: &ids})
		if (createErr == nil) != valid || (updateErr == nil) != valid {
			t.Fatalf("ids %v: create %v, update %v", ids, createErr, updateErr)
		}
	})
}
