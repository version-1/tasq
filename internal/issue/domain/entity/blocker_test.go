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
		if strings.HasPrefix(tc.reason, command) {
			if c.Body != tc.want || !strings.Contains(c.Details, "[REDACTED]") || strings.Contains(c.Details, "secret") {
				t.Errorf("%q: %+v", tc.reason, c)
			}
			continue
		}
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

func TestApprovalReason(t *testing.T) {
	const prefix = "approval_required: denied\n\nmethod: item/other/requestApproval\npayload: "
	for _, value := range []string{`null`, `"  "`, `42`, `{}`} {
		c := (FailureReport{Reason: prefix + `{"reason":` + value + `}`}).Comment(Issue{})
		if c.Body != "Approval is required to continue." {
			t.Fatal(c.Body)
		}
	}
	reason := strings.Repeat("長", 4200) + "**end**"
	c := (FailureReport{Reason: prefix + `{"reason":"` + reason + `"}`}).Comment(Issue{Title: "修正"})
	if c.Body != "続行には承認が必要です。\n\n"+reason || !strings.Contains(c.Details, "... truncated") {
		t.Fatal("unexpected reason limits")
	}
	file := strings.Replace(prefix, "other", "fileChange", 1)
	c = (FailureReport{Reason: file + `{"reason":"Write access\nrequired"}`}).Comment(Issue{})
	if c.Body != "A file change requires approval.\n\nWrite access\nrequired" {
		t.Fatal(c.Body)
	}
}

func TestApprovalCredentials(t *testing.T) {
	const prefix = "approval_required: denied\n\nmethod: item/commandExecution/requestApproval\npayload: "
	c := (FailureReport{Reason: prefix + `{"command":"npm ci --password 'hidden value'","reason":"Install with API_KEY=hidden and --token \"hidden value\"","commandActions":[{"command":"Authorization: Bearer hidden","accessToken":"hidden","secret":"hidden"}]}`}).Comment(Issue{})
	if c.Body != "Running `npm` requires approval.\n\nInstall with API_KEY=[REDACTED] and --token [REDACTED]" || strings.Contains(c.Details, "hidden") || strings.Count(c.Details, "[REDACTED]") != 6 {
		t.Fatalf("%+v", c)
	}
	ordinary := (FailureReport{Reason: "turn_failed: TOKEN=unchanged"}).Comment(Issue{})
	if !strings.Contains(ordinary.Details, "TOKEN=unchanged") {
		t.Fatal(ordinary.Details)
	}
}

func TestApprovalPolicyArguments(t *testing.T) {
	const message = `approval_required: denied

method: item/commandExecution/requestApproval
payload: {"command":"tool --password hidden","reason":"Install basic dependencies with tool --password hidden","proposedExecpolicyAmendment":["tool","--password","hidden"],"availableDecisions":[{"acceptWithExecpolicyAmendment":{"execpolicy_amendment":["tool","--token","hidden","--verbose"]}}]}`
	c := (FailureReport{Reason: message}).Comment(Issue{})
	if !strings.Contains(c.Body, "basic dependencies") || strings.Contains(c.Body+c.Details, "hidden") || strings.Count(c.Details, maskedValue) != 4 || !strings.Contains(c.Details, "--verbose") {
		t.Fatalf("%+v", c)
	}
}
