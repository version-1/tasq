package config

import (
	"errors"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Agent struct {
	Addr, TrackerURL, WebURL, BinDir string
	Limit                            int
	Timeout                          time.Duration
	Model, ReasoningEffort           string
}

var modelName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func (a Agent) Validate() error {
	addr, err := netip.ParseAddrPort(a.Addr)
	if err != nil || !addr.Addr().IsLoopback() || addr.Port() == 0 {
		return errors.New("addr must be a loopback IP with a nonzero port")
	}
	u, err := url.Parse(a.TrackerURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
		u.Hostname() == "" || u.User != nil || strings.ContainsAny(a.TrackerURL, "?#") ||
		strings.HasSuffix(u.Host, ":") || (u.EscapedPath() != "" && u.EscapedPath() != "/") {
		return errors.New("tracker-url must be an HTTP(S) origin")
	}
	if u.Port() != "" {
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		if err != nil || port == 0 {
			return errors.New("invalid tracker port")
		}
	}
	if !filepath.IsAbs(a.BinDir) {
		return errors.New("bin-dir must be absolute")
	}
	if a.Limit <= 0 || a.Timeout <= 0 {
		return errors.New("limit and timeout must be positive")
	}
	if a.Model != "" && !modelName.MatchString(a.Model) {
		return errors.New("invalid model name")
	}
	switch a.ReasoningEffort {
	case "", "none", "minimal", "low", "medium", "high", "xhigh":
		return nil
	default:
		return errors.New("invalid reasoning effort")
	}
}
