package schedule

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type field struct {
	values   [60]bool
	wildcard bool
}

type expression struct{ minute, hour, day, month, weekday field }

var spaces = regexp.MustCompile(" +")
var term = regexp.MustCompile(`^(\*|[0-9]{1,2})(?:-([0-9]{1,2}))?(?:/([1-9][0-9]*))?$`)

func parse(formula string) (*expression, error) {
	parts := spaces.Split(formula, -1)
	if len(parts) != 5 {
		return nil, errors.New("cron_formula requires five fields")
	}
	var e expression
	for i, spec := range []struct {
		target   *field
		min, max int
	}{
		{&e.minute, 0, 59}, {&e.hour, 0, 23}, {&e.day, 1, 31}, {&e.month, 1, 12}, {&e.weekday, 0, 6},
	} {
		for _, item := range strings.Split(parts[i], ",") {
			if !spec.target.add(item, spec.min, spec.max) {
				return nil, fmt.Errorf("invalid cron_formula field %d: %q", i+1, parts[i])
			}
		}
	}
	return &e, nil
}

func (f *field) add(item string, min, max int) bool {
	m := term.FindStringSubmatch(item)
	if m == nil {
		return false
	}
	step := 1
	if m[3] != "" {
		n, err := strconv.Atoi(m[3])
		if err != nil {
			return false
		}
		step = n
	}
	lo, hi := min, max
	if m[1] == "*" {
		if m[2] != "" {
			return false
		}
		f.wildcard = f.wildcard || step == 1
	} else {
		if max == 6 && (len(m[1]) > 1 || len(m[2]) > 1) {
			return false
		}
		lo, _ = strconv.Atoi(m[1])
		if m[2] != "" {
			hi, _ = strconv.Atoi(m[2])
		} else if m[3] == "" {
			hi = lo
		}
	}
	if lo < min || hi > max || lo > hi {
		return false
	}
	for i := lo; i <= hi; i += step {
		f.values[i] = true
		if step > hi-i {
			break
		}
	}
	return true
}

func (e *expression) matchesDate(t time.Time) bool {
	if !e.month.values[t.Month()] {
		return false
	}
	day, weekday := e.day.values[t.Day()], e.weekday.values[t.Weekday()]
	if e.day.wildcard || e.weekday.wildcard {
		return day && weekday
	}
	return day || weekday
}

// Eight years covers the leap-day gap across a non-leap century.
// Walk elapsed time so both occurrences of a repeated hour remain reachable.
func (e *expression) matchFrom(start time.Time) (time.Time, error) {
	limit := start.UTC().AddDate(8, 0, 0)
	for t := start; !t.After(limit); {
		offset := time.Duration(t.Second())*time.Second + time.Duration(t.Nanosecond())
		advance := time.Minute - offset
		if !e.matchesDate(t) || !e.hour.values[t.Hour()] {
			advance += time.Duration(59-t.Minute()) * time.Minute
		} else if offset == 0 && e.minute.values[t.Minute()] {
			return t, nil
		}
		// A transition can start a matching hour away from the hour boundary.
		_, end := t.ZoneBounds()
		next := t.Add(advance)
		if end.After(t) && end.Before(next) {
			next = end
		}
		t = next
	}
	return time.Time{}, errors.New("cron_formula has no match within eight years")
}
