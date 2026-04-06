package semver

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var semverPattern = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)

type Version struct {
	Major int
	Minor int
	Patch int
	Pre   []string
	Build string
}

func Parse(raw string) (Version, error) {
	matches := semverPattern.FindStringSubmatch(raw)
	if matches == nil {
		return Version{}, fmt.Errorf("invalid semver version %q", raw)
	}

	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	patch, _ := strconv.Atoi(matches[3])

	version := Version{
		Major: major,
		Minor: minor,
		Patch: patch,
		Build: matches[5],
	}

	if matches[4] != "" {
		version.Pre = strings.Split(matches[4], ".")
	}

	return version, nil
}

func Bump(raw, kind string) (string, error) {
	version, err := Parse(raw)
	if err != nil {
		return "", err
	}
	return version.Bump(kind).String(), nil
}

func (v Version) Bump(kind string) Version {
	v.Build = ""

	switch kind {
	case "patch":
		if len(v.Pre) == 0 {
			v.Patch++
		}
		v.Pre = nil
	case "minor":
		v.Minor++
		v.Patch = 0
		v.Pre = nil
	case "major":
		v.Major++
		v.Minor = 0
		v.Patch = 0
		v.Pre = nil
	case "alpha", "beta":
		v = v.bumpPrerelease(kind)
	default:
		panic(fmt.Sprintf("unsupported bump kind %q", kind))
	}

	return v
}

func (v Version) String() string {
	version := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		version += "-" + strings.Join(v.Pre, ".")
	}
	if v.Build != "" {
		version += "+" + v.Build
	}
	return version
}

func (v Version) bumpPrerelease(label string) Version {
	if len(v.Pre) == 0 {
		v.Patch++
		v.Pre = []string{label, "1"}
		return v
	}

	if v.Pre[0] == label {
		last := len(v.Pre) - 1
		if next, err := strconv.Atoi(v.Pre[last]); err == nil {
			v.Pre[last] = strconv.Itoa(next + 1)
			return v
		}
		v.Pre = append(v.Pre, "1")
		return v
	}

	v.Pre = []string{label, "1"}
	return v
}
