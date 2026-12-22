package entity

import (
	"encoding/json"
	"regexp"
	"strings"
)

const maskedValue = "[REDACTED]"
const credentialName = `(?:[\w-]+[_-])?(?:token|password|passwd|secret|api[_-]?key|access[_-]?token|refresh[_-]?token|client[_-]?secret|private[_-]?key)`

var (
	credentialFlag  = regexp.MustCompile(`(?i)^--` + credentialName + `$`)
	credentialField = regexp.MustCompile(`(?i)^(?:` + credentialName + `|authorization|cookie)$`)
	credentialValue = regexp.MustCompile(`(?i)(\b` + credentialName + `\s*[:=]\s*|--` + credentialName + `\s+)(?:"(?:\\.|[^"\\])*"|'[^']*'|[^\s;&|'"]+)`)
	authHeader      = regexp.MustCompile(`(?i)(\b(?:bearer|authorization\s*:\s*basic)\s+)[a-z0-9+._~/-]+=*`)
	knownToken      = regexp.MustCompile(`\b(?:gh[pousr]_|github_pat_|sk-)[a-zA-Z0-9_-]{16,}`)
)

func isApprovalFailure(first string) bool {
	return strings.HasPrefix(first, "approval_required") || first == "approval required"
}

func maskCredentials(s string) string {
	s = authHeader.ReplaceAllString(s, "$1"+maskedValue)
	s = credentialValue.ReplaceAllString(s, "$1"+maskedValue)
	return knownToken.ReplaceAllString(s, maskedValue)
}

func maskApproval(message string) (string, map[string]any) {
	header, payload, found := strings.Cut(message, "\npayload: ")
	header = maskCredentials(header)
	if !found {
		return header, nil
	}
	prefix := header + "\npayload: "
	// A truncated payload may end in the middle of a quoted credential.
	if !json.Valid([]byte(payload)) {
		return prefix + maskedValue, nil
	}
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	var data map[string]any
	if decoder.Decode(&data) != nil {
		return prefix + maskedValue, nil
	}
	clean, changed := maskApprovalValue(data)
	if !changed {
		return prefix + payload, data
	}
	encoded, err := json.Marshal(clean)
	if err != nil {
		return prefix + maskedValue, nil
	}
	return prefix + string(encoded), data
}

func maskApprovalValue(value any) (any, bool) {
	changed := false
	switch v := value.(type) {
	case string:
		clean := maskCredentials(v)
		return clean, clean != v
	case map[string]any:
		for key, item := range v {
			if credentialField.MatchString(key) {
				v[key] = maskedValue
				changed = true
				continue
			}
			clean, masked := maskApprovalValue(item)
			v[key] = clean
			changed = changed || masked
		}
	case []any:
		for i, item := range v {
			// Suggested execution policies represent a command as separate arguments.
			if flag, ok := item.(string); ok && credentialFlag.MatchString(flag) && i+1 < len(v) {
				v[i+1] = maskedValue
				changed = true
			}
			clean, masked := maskApprovalValue(item)
			v[i] = clean
			changed = changed || masked
		}
	}
	return value, changed
}
