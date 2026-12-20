package entity

import "regexp"

var githubPR = regexp.MustCompile(`^https://github\.com/[a-zA-Z0-9][a-zA-Z0-9-]*/[a-zA-Z0-9_.-]+/pull/[1-9][0-9]*/?$`)

func IsGitHubPullRequest(url string) bool {
	return githubPR.MatchString(url) && !invalidRepo.MatchString(url)
}

var invalidRepo = regexp.MustCompile(`/\.{1,2}/`)

func (i Issue) ReviewPR() string {
	if i.Status == StatusReview {
		for _, a := range i.Artifacts {
			if a.Type == ArtifactTypePullRequest && IsGitHubPullRequest(a.DataValue) {
				return a.DataValue
			}
		}
	}
	return ""
}
