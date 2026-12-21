package entity

import (
	"strings"
	"testing"
)

func TestFailureComment(t *testing.T) {
	const command = "approval_required: denied\n\nmethod: item/commandExecution/requestApproval\npayload: "
	const file = "approval_required: denied\n\nmethod: item/fileChange/requestApproval\npayload: "
	for _, tc := range []struct{ title, description, reason, want string }{
		{"Build", "", command + `{"command":"/usr/bin/git push --token secret"}`, "Running `git` requires approval."},
		{"Build", "ビルド", command + `{"command":"make TOKEN=secret"}`, "`make` の実行には承認が必要です。"},
		{"更新", "", file + `{"path":"/secret/設定.go"}`, "`設定.go` の変更には承認が必要です。"},
		{"Edit", "", file + `{"filePath":"src/app.go"}`, "Changing `app.go` requires approval."},
		{"", "", file + `{"itemId":"secret"}`, "A file change requires approval."},
		{"", "", command + `{"command":"TOKEN=/secret make"}`, "Command execution requires approval."},
		{"", "", command + `{"command":"secret"`, "Command execution requires approval."},
		{"", "", "approval_required", "Approval is required to continue."},
		{"", "あ", "turn_timeout: 45s", "Codex のターンがタイムアウトしました (45s)。"},
		{"", "", "initialize response_timeout: 500ms", "Timed out waiting for Codex to respond (500ms)."},
		{"", "", "stall_timeout: 1m0s", "Codex stopped sending events (1m0s)."},
		{"", "", "turn_timeout: secret", "The Codex turn timed out."},
		{"", "", "startup_failed: secret", "Codex failed to start."},
		{"", "", "secret", "The task failed."},
		{"", "", "", "The task failed."},
	} {
		c := (FailureReport{OperationID: "run-1", Reason: tc.reason}).Comment(Issue{Title: tc.title, Description: tc.description})
		if c.Body != tc.want || c.Details != "```text\nOperation run-1 failed.\n\nError: "+tc.reason+"\n```" {
			t.Errorf("%q: %+v", tc.reason, c)
		}
	}
}

func TestFailureDetailsLimitAndFence(t *testing.T) {
	reason := "\n```\n" + strings.Repeat("長", 3995)
	c := (FailureReport{OperationID: "id", Reason: reason + "extra"}).Comment(Issue{})
	if !strings.HasPrefix(c.Details, "````text\n") || !strings.HasSuffix(c.Details, reason+"... truncated\n````") {
		t.Fatal("expected intact fenced log truncated at 4000 runes")
	}
}
