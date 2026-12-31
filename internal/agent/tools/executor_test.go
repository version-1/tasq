package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	projects = `[{"id":1,"key":"alpha","location":"/secret"},{"id":2,"key":"private"}]`
	own      = `{"id":7,"projectId":1,"projectKey":"alpha"}`
	foreign  = `{"id":8,"projectId":2,"projectKey":"private"}`
)

func TestInvalidRequestsNeverStartCLI(t *testing.T) {
	e := Executor{projectID: 1, run: func(context.Context, ...string) ([]byte, error) {
		t.Fatal("unexpected CLI call")
		return nil, nil
	}}
	for _, input := range []string{
		`{}`, `null`, `[]`, `{"operation":"project.get"}{}`,
		`{"operation":"project.list"}`, `{"operation":"project.settings"}`,
		`{"operation":"issue.delete","issueId":7}`, `{"operation":"workflow.update"}`,
		`{"operation":"agent.list"}`, `{"operation":"api"}`, `{"operation":"config"}`,
		`{"operation":"issue.list","project":"private"}`,
		`{"operation":"issue.list","projectId":2}`,
		`{"operation":"issue.list","args":["--all"]}`,
		`{"operation":"issue.list","apiUrl":"http://invalid"}`,
		`{"operation":"issue.get","issueId":7,"issueId":8}`,
		`{"operation":"issue.get","issueId":7,"IssueId":8}`,
		`{"operation":"issue.get","issueId":-1}`,
		`{"operation":"issue.get","issueId":"7"}`,
		`{"operation":"issue.create","issueId":7,"title":"x"}`,
		`{"operation":"issue.create","title":"x","attach":"/etc/passwd"}`,
		`{"operation":"issue.create","title":"x","dependency_ids":[1,1]}`,
		`{"operation":"issue.create","title":"x","dependency_ids":[0]}`,
		`{"operation":"issue.create","title":"x","priority":"invalid"}`,
		`{"operation":"issue.create","title":"x","status":"invalid"}`,
		`{"operation":"issue.create","title":null}`,
		`{"operation":"issue.update","issueId":7}`,
		`{"operation":"issue.update","issueId":7,"dependency_ids":[7]}`,
		`{"operation":"issue.update","issueId":7,"title":"x","autoOk":true}`,
		`{"operation":"comment.add","issueId":7,"body":"hello","author":"other"}`,
		`{"operation":"comment.add","issueId":7,"body":"x\u0000"}`,
		`{"operation":"comment.add","issueId":7,"body":"x","type":"invalid"}`,
		`{"operation":"comment.list","issueId":7,"body":"x"}`,
	} {
		if out, err := e.Execute(t.Context(), []byte(input)); err != ErrInvalid || out != nil {
			t.Errorf("%s: %s %v", input, out, err)
		}
	}
}

func TestOwnershipFailuresOnlyRead(t *testing.T) {
	for _, tc := range []struct{ input, owners, issue string }{
		{`{"operation":"issue.create","title":"x"}`, `[]`, ""},
		{`{"operation":"issue.create","title":"x"}`, `[{"id":1,"key":"a"},{"id":2,"key":"a"}]`, ""},
		{`{"operation":"comment.add","issueId":8,"body":"x"}`, projects, foreign},
		{`{"operation":"comment.list","issueId":8}`, projects, own},
		{`{"operation":"issue.update","issueId":7,"title":"x"}`, projects, `{"id":7,"projectId":1,"projectKey":"private"}`},
		{`{"operation":"issue.create","title":"x","dependency_ids":[8]}`, projects, foreign},
		{`{"operation":"issue.update","issueId":7,"dependency_ids":[8]}`, projects, own},
		{`{"operation":"issue.get","issueId":7}`, projects, `{"id":7,"projectId":1,"projectKey":"alpha","dependency_ids":[8]}`},
		{`{"operation":"issue.get","issueId":7}`, projects, `{"id":7}`},
		{`{"operation":"issue.get","issueId":7}`, projects, "broken"},
		{`{"operation":"issue.get","issueId":7}`, projects, ""},
		{`{"operation":"issue.list"}`, projects, "[" + own + "," + foreign + "]"},
		{`{"operation":"issue.list"}`, projects, `[{"id":7,"projectId":1,"projectKey":"alpha","dependency_ids":[8]}]`},
	} {
		e := Executor{projectID: 1, run: func(_ context.Context, args ...string) ([]byte, error) {
			switch strings.Join(args, " ") {
			case "project list":
				return []byte(tc.owners), nil
			case "issue get 7", "issue get 8", "issue list --project=alpha":
				if tc.issue == "" {
					return nil, errors.New("sensitive details")
				}
				return []byte(tc.issue), nil
			default:
				t.Fatalf("unexpected call %q", args)
				return nil, nil
			}
		}}
		if out, err := e.Execute(t.Context(), []byte(tc.input)); err != ErrDenied || out != nil {
			t.Errorf("%s: %s %v", tc.input, out, err)
		}
	}
}

func TestUnverifiedOutputIsNotReturned(t *testing.T) {
	for _, tc := range []struct{ input, result string }{
		{`{"operation":"comment.list","issueId":7}`, `[{"id":1,"issueId":8}]`},
		{`{"operation":"comment.add","issueId":7,"body":"x"}`, `{"id":1,"issueId":8}`},
		{`{"operation":"issue.create","title":"x"}`, foreign},
		{`{"operation":"issue.update","issueId":7,"title":"x"}`, `{"id":9,"projectId":1,"projectKey":"alpha"}`},
		{`{"operation":"issue.update","issueId":7,"title":"x"}`, `{"id":7,"projectId":1,"projectKey":"alpha","dependency_ids":[8]}`},
	} {
		e := Executor{projectID: 1, run: func(_ context.Context, args ...string) ([]byte, error) {
			switch strings.Join(args, " ") {
			case "project list":
				return []byte(projects), nil
			case "issue get 7":
				return []byte(own), nil
			default:
				return []byte(tc.result), nil
			}
		}}
		if out, err := e.Execute(t.Context(), []byte(tc.input)); err != ErrDenied || out != nil {
			t.Errorf("%s: %s %v", tc.input, out, err)
		}
	}
}

func TestFixedCLI(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TQ_API_URL", "http://invalid")
	script := `#!/bin/sh
[ -z "$TQ_API_URL" ] || exit 1
printf '%s\n' "$@" >> "$0.log"
case "$3 $4" in
 "project list") echo '` + projects + `' ;;
 "issue get"|"issue update") echo '` + own + `' ;;
 "issue create") echo '{"id":9,"projectId":1,"projectKey":"alpha","dependency_ids":[7]}' ;;
 "comment add") echo '{"id":1,"issueId":7}' ;;
 *) exit 1 ;;
esac
`
	path := filepath.Join(dir, "tqdev")
	if err := os.WriteFile(path, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	e, err := New(1, dir, "http://localhost:9000", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{
		`{"operation":"project.get"}`,
		`{"operation":"issue.create","title":"--api-url=http://invalid","description":"--attach=/file","dependency_ids":[7]}`,
		`{"operation":"issue.update","issueId":7,"description":"","dependency_ids":[]}`,
		`{"operation":"comment.add","issueId":7,"type":"progress","body":"--output=text $(false)"}`,
	} {
		out, err := e.Execute(t.Context(), []byte(input))
		if err != nil || strings.Contains(string(out), "private") || strings.Contains(string(out), "secret") {
			t.Fatalf("%s: %s %v", input, out, err)
		}
	}
	log, err := os.ReadFile(path + ".log")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, args := range [][]string{
		{"project", "list"},
		{"project", "list"}, {"issue", "get", "7"}, {"issue", "create", "--project=alpha", "--title=--api-url=http://invalid", "--description=--attach=/file", "--dependency=7"},
		{"project", "list"}, {"issue", "get", "7"}, {"issue", "update", "7", "--description=", "--clear-dependencies"},
		{"project", "list"}, {"issue", "get", "7"}, {"comment", "add", "7", "--author=codex", "--type=progress", "--body=--output=text $(false)"},
	} {
		want = append(want, "--api-url=http://localhost:9000", "--output=json")
		want = append(want, args...)
	}
	if !slices.Equal(strings.Split(strings.TrimSuffix(string(log), "\n"), "\n"), want) {
		t.Fatalf("unexpected arguments: %s", log)
	}
}
