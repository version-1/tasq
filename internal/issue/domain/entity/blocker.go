package entity

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
)

var japaneseText = regexp.MustCompile(`[\p{Hiragana}\p{Katakana}\p{Han}]`)
var safeName = regexp.MustCompile(`^[\pL\pN_.][\pL\pN_.+-]{0,79}$`)
var executablePath = regexp.MustCompile(`^[\pL\pN_./+-]+$`)

func (i Issue) blockerText(en, ja string) string {
	if japaneseText.MatchString(i.Title) || japaneseText.MatchString(i.Description) {
		return ja
	}
	return en
}

func (f FailureReport) Comment(issue Issue) CreateCommentInput {
	message := f.Reason
	first, _, _ := strings.Cut(message, "\n")
	var summary string
	if isApprovalFailure(first) {
		var params map[string]any
		message, params = maskApproval(message)
		summary = issue.approvalSummary(message, params)
	} else {
		summary = issue.failureSummary(first)
	}
	reason := []rune(message)
	if len(reason) > 4000 {
		reason = append(reason[:4000], []rune("... truncated")...)
	}
	return CreateCommentInput{
		Author:  "tasq",
		Type:    CommentBlocker,
		Body:    summary,
		Details: errorBlock(fmt.Sprintf("Operation %s failed.\n\nError: %s", f.OperationID, string(reason))),
	}
}

func (i Issue) AutoOKFailure(message string) CreateCommentInput {
	return CreateCommentInput{
		Author:  "tasq-auto-ok",
		Type:    CommentBlocker,
		Body:    i.blockerText("Auto OK disabled: could not send ok and resume.", "ok を送信して作業を再開できなかったため、Auto OK を無効にしました。"),
		Details: errorBlock(message),
	}
}

func errorBlock(message string) string {
	// Keep pasted Markdown inside the log even when it contains code fences.
	fence := "```"
	for line := range strings.SplitSeq(message, "\n") {
		line = strings.TrimSpace(line)
		if n := len(line) - len(strings.TrimLeft(line, "`")); n >= len(fence) {
			fence = strings.Repeat("`", n+1)
		}
	}
	return fence + "text\n" + message + "\n" + fence
}

func (i Issue) failureSummary(first string) string {
	switch {
	case strings.HasPrefix(first, "startup_failed:"), first == "startup failed", first == "codex command is required":
		return i.blockerText("Codex failed to start.", "Codex を起動できませんでした。")
	case strings.HasPrefix(first, "turn_failed:"):
		return i.blockerText("The Codex turn failed.", "Codex のターンが失敗しました。")
	case strings.HasPrefix(first, "codex app-server exited"):
		return i.blockerText("The Codex app-server exited unexpectedly.", "Codex app-server が予期せず終了しました。")
	}
	kind, duration, _ := strings.Cut(first, ": ")
	var summary string
	switch {
	case kind == "turn_timeout":
		summary = i.blockerText("The Codex turn timed out", "Codex のターンがタイムアウトしました")
	case kind == "stall_timeout":
		summary = i.blockerText("Codex stopped sending events", "Codex からのイベントが途絶えました")
	case strings.HasSuffix(kind, " response_timeout"):
		summary = i.blockerText("Timed out waiting for Codex to respond", "Codex の応答待ちがタイムアウトしました")
	default:
		return i.blockerText("The task failed.", "タスクの実行に失敗しました。")
	}
	if d, err := time.ParseDuration(duration); err == nil && d > 0 {
		summary += " (" + d.String() + ")"
	}
	return summary + i.blockerText(".", "。")
}

func (i Issue) approvalSummary(message string, params map[string]any) string {
	_, rest, _ := strings.Cut(message, "\n")
	method, _, _ := strings.Cut(strings.TrimSpace(rest), "\npayload: ")
	summary := i.approvalTarget(method, params)
	if reason, _ := params["reason"].(string); strings.TrimSpace(reason) != "" {
		return summary + "\n\n" + reason
	}
	return summary
}

func (i Issue) approvalTarget(method string, params map[string]any) string {
	switch method {
	case "method: item/commandExecution/requestApproval":
		// Only consider the executable. Never search arguments for a command.
		command, _ := params["command"].(string)
		if words := strings.Fields(command); len(words) > 0 && executablePath.MatchString(words[0]) {
			if name := path.Base(words[0]); validTarget(name) {
				return fmt.Sprintf(i.blockerText("Running `%s` requires approval.", "`%s` の実行には承認が必要です。"), name)
			}
		}
		return i.blockerText("Command execution requires approval.", "コマンドの実行には承認が必要です。")
	case "method: item/fileChange/requestApproval":
		file, _ := params["path"].(string)
		filePath, _ := params["filePath"].(string)
		name := path.Base(strings.ReplaceAll(cmp.Or(file, filePath), "\\", "/"))
		if validTarget(name) {
			return fmt.Sprintf(i.blockerText("Changing `%s` requires approval.", "`%s` の変更には承認が必要です。"), name)
		}
		return i.blockerText("A file change requires approval.", "ファイルの変更には承認が必要です。")
	}
	return i.blockerText("Approval is required to continue.", "続行には承認が必要です。")
}

func validTarget(name string) bool {
	return name != "." && name != ".." && safeName.MatchString(name)
}
