package protocol

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SemVersion is a semantic version: major.minor.patch with an optional
// pre-release. Build metadata is ignored, as semver orders versions.
type SemVersion struct {
	Major, Minor, Patch uint64
	Pre                 []string
}

// ParseVersion reads a version such as 1.2.3 or 1.2.3-beta.1+build.
func ParseVersion(s string) (SemVersion, error) {
	if i := strings.IndexByte(s, '+'); i >= 0 {
		s = s[:i]
	}
	var v SemVersion
	core := s
	if i := strings.IndexByte(s, '-'); i >= 0 {
		core = s[:i]
		v.Pre = strings.Split(s[i+1:], ".")
		for _, p := range v.Pre {
			if p == "" {
				return SemVersion{}, fmt.Errorf("invalid pre-release in %q", s)
			}
		}
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return SemVersion{}, fmt.Errorf("version %q needs major.minor.patch", s)
	}
	nums := [3]*uint64{&v.Major, &v.Minor, &v.Patch}
	for i, p := range parts {
		n, err := parseNumber(p)
		if err != nil {
			return SemVersion{}, fmt.Errorf("version %q: %w", s, err)
		}
		*nums[i] = n
	}
	return v, nil
}

func parseNumber(p string) (uint64, error) {
	if p == "" || (len(p) > 1 && p[0] == '0') {
		return 0, fmt.Errorf("invalid number %q", p)
	}
	return strconv.ParseUint(p, 10, 64)
}

// Compare returns -1, 0 or 1 as v is lower than, equal to or higher than o.
func (v SemVersion) Compare(o SemVersion) int {
	for _, d := range [][2]uint64{{v.Major, o.Major}, {v.Minor, o.Minor}, {v.Patch, o.Patch}} {
		if d[0] != d[1] {
			if d[0] < d[1] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(v.Pre) == 0 && len(o.Pre) == 0:
		return 0
	case len(v.Pre) == 0:
		return 1
	case len(o.Pre) == 0:
		return -1
	}
	for i := 0; i < len(v.Pre) && i < len(o.Pre); i++ {
		if c := comparePre(v.Pre[i], o.Pre[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(v.Pre) < len(o.Pre):
		return -1
	case len(v.Pre) > len(o.Pre):
		return 1
	}
	return 0
}

func comparePre(a, b string) int {
	an, aerr := strconv.ParseUint(a, 10, 64)
	bn, berr := strconv.ParseUint(b, 10, 64)
	switch {
	case aerr == nil && berr == nil:
		switch {
		case an < bn:
			return -1
		case an > bn:
			return 1
		}
		return 0
	case aerr == nil:
		return -1
	case berr == nil:
		return 1
	}
	return strings.Compare(a, b)
}

// String writes the version back.
func (v SemVersion) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		s += "-" + strings.Join(v.Pre, ".")
	}
	return s
}

type comparator struct {
	op      string
	version SemVersion
	parts   int
}

// VersionRange is a comma-separated list of comparators, as Cargo writes
// them: >=1.2.0, <2, ^1.2, ~1.2.3, =1.0.0, 1.2 (caret) or *.
type VersionRange struct {
	comparators []comparator
}

// ParseRange reads a version range.
func ParseRange(s string) (VersionRange, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return VersionRange{}, errors.New("empty version range")
	}
	var r VersionRange
	if s == "*" {
		return r, nil
	}
	for _, part := range strings.Split(s, ",") {
		c, err := parseComparator(strings.TrimSpace(part))
		if err != nil {
			return VersionRange{}, err
		}
		r.comparators = append(r.comparators, c)
	}
	return r, nil
}

func parseComparator(s string) (comparator, error) {
	op := ""
	for _, candidate := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
		if strings.HasPrefix(s, candidate) {
			op = candidate
			s = strings.TrimSpace(s[len(candidate):])
			break
		}
	}
	if op == "" {
		op = "^"
	}
	core, pre, _ := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return comparator{}, fmt.Errorf("invalid comparator %q", s)
	}
	full := make([]string, 3)
	written := 0
	for i := range full {
		full[i] = "0"
		if i < len(parts) && parts[i] != "*" && parts[i] != "x" {
			full[i] = parts[i]
			written = i + 1
		} else if i < len(parts) {
			break
		}
	}
	text := strings.Join(full, ".")
	if pre != "" {
		text += "-" + pre
	}
	v, err := ParseVersion(text)
	if err != nil {
		return comparator{}, err
	}
	if written == 0 {
		return comparator{op: "*"}, nil
	}
	return comparator{op: op, version: v, parts: written}, nil
}

// Contains reports whether v satisfies every comparator.
func (r VersionRange) Contains(v SemVersion) bool {
	for _, c := range r.comparators {
		if !c.matches(v) {
			return false
		}
	}
	return true
}

func (c comparator) matches(v SemVersion) bool {
	cmp := v.Compare(c.version)
	switch c.op {
	case "*":
		return true
	case ">=":
		return cmp >= 0
	case ">":
		return cmp > 0
	case "<=":
		return cmp <= 0
	case "<":
		return cmp < 0
	case "=":
		return c.withinPrefix(v)
	case "~":
		return cmp >= 0 && c.belowTilde(v)
	case "^":
		return cmp >= 0 && c.belowCaret(v)
	}
	return false
}

func (c comparator) withinPrefix(v SemVersion) bool {
	switch c.parts {
	case 1:
		return v.Major == c.version.Major
	case 2:
		return v.Major == c.version.Major && v.Minor == c.version.Minor
	}
	return v.Compare(c.version) == 0
}

func (c comparator) belowTilde(v SemVersion) bool {
	if c.parts == 1 {
		return v.Major == c.version.Major
	}
	return v.Major == c.version.Major && v.Minor == c.version.Minor
}

func (c comparator) belowCaret(v SemVersion) bool {
	w := c.version
	switch {
	case w.Major > 0 || c.parts == 1:
		return v.Major == w.Major
	case w.Minor > 0 || c.parts == 2:
		return v.Major == 0 && v.Minor == w.Minor
	}
	return v.Major == 0 && v.Minor == 0 && v.Patch == w.Patch
}
