package managed

import (
	"errors"
	"net/url"
	"path"
	"regexp"
	"strings"
)

var scp = regexp.MustCompile(`^([a-zA-Z0-9_][a-zA-Z0-9_.-]*@)?([a-zA-Z0-9][a-zA-Z0-9.-]*):([a-zA-Z0-9_~][a-zA-Z0-9._~/-]*)$`)
var sshUser = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)
var invalidRemote = errors.New("expected a credential-free HTTPS or SSH Git remote")

// Repository returns the repository name without expanding Git URL rewrites.
func Repository(remote string) (string, error) {
	if strings.ContainsAny(remote, "\x00\r\n\t ?#%\\") {
		return "", invalidRemote
	}
	var p string
	if m := scp.FindStringSubmatch(remote); m != nil {
		if m[1] == "" && (strings.EqualFold(m[2], "file") || strings.EqualFold(m[2], "ext")) {
			return "", invalidRemote
		}
		p = m[3]
	} else {
		u, err := url.Parse(remote)
		if err != nil || (u.Scheme != "ssh" && u.Scheme != "https") || u.Hostname() == "" || strings.HasPrefix(u.Hostname(), "-") || u.Path == "" || strings.ContainsAny(u.Hostname(), "@;|$") {
			return "", invalidRemote
		}
		if u.User != nil {
			if _, password := u.User.Password(); password || u.Scheme != "ssh" || !sshUser.MatchString(u.User.Username()) {
				return "", invalidRemote
			}
		}
		p = u.Path
	}
	name := strings.TrimSuffix(path.Base(p), ".git")
	if name == "" || name == "." || name == ".." || name == "/" {
		return "", invalidRemote
	}
	return name, nil
}
