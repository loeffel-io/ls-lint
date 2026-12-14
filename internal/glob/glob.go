package glob

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/loeffel-io/ls-lint/v2/internal/config"
	"github.com/loeffel-io/ls-lint/v2/internal/rule"
)

func Index(filesystem fs.FS, index config.RuleIndex, files bool) (err error) {
	// Expand shorter keys first. A key below a wildcard still contains the
	// wildcard (src/*/models), so globbing it only finds children that
	// already exist. Deriving the concrete keys from the matches of the
	// parent (src/api, src/users) also creates entries for the children
	// that are missing (src/api/models), which the exists check needs.
	queue := make([]string, 0)
	for key := range index {
		if strings.ContainsAny(key, "*{}") {
			queue = append(queue, key)
		}
	}
	slices.SortFunc(queue, func(a, b string) int {
		if diff := strings.Count(a, "/") - strings.Count(b, "/"); diff != 0 {
			return diff
		}
		return strings.Compare(a, b)
	})

	for len(queue) > 0 {
		key := queue[0]
		queue = queue[1:]

		value, ok := index[key]
		if !ok {
			continue
		}

		var matches []string
		if matches, err = doublestar.Glob(filesystem, key); err != nil {
			return err
		}

		if len(matches) == 0 {
			// keep the key, an exists rule below it may still need it
			// https://github.com/loeffel-io/ls-lint/issues/249
			continue
		}

		expanded := false
		for _, match := range matches {
			var matchInfo fs.FileInfo

			if matchInfo, err = fs.Stat(filesystem, match); err != nil {
				return err
			}

			if !files && !matchInfo.IsDir() {
				continue
			}
			expanded = true

			if _, ok := index[match]; !ok {
				index[match] = copyRules(value)
			}

			for otherKey, otherValue := range index {
				suffix, isChild := childSuffix(key, otherKey)
				if !isChild {
					continue
				}

				concrete := match + suffix
				if _, ok := index[concrete]; ok {
					continue
				}

				index[concrete] = copyRules(otherValue)

				if strings.ContainsAny(concrete, "*{}") {
					queue = append(queue, concrete)
				}
			}
		}

		if expanded {
			delete(index, key)
		}
	}

	return nil
}

func copyRules(rules map[string][]rule.Rule) map[string][]rule.Rule {
	valueCopy := make(map[string][]rule.Rule, len(rules))

	for k, rs := range rules {
		valueCopy[k] = make([]rule.Rule, len(rs))
		for i, r := range rs {
			valueCopy[k][i] = r.Copy()
		}
	}

	return valueCopy
}

// childSuffix returns the part of otherKey below key, including the
// leading slash, if otherKey is nested below key. Segments are compared
// as whole segments so that "src/*" is not treated as the parent of
// "src/**/x".
func childSuffix(key string, otherKey string) (string, bool) {
	keySegments := strings.Split(key, "/")
	otherSegments := strings.Split(otherKey, "/")

	if len(otherSegments) <= len(keySegments) {
		return "", false
	}

	for i, segment := range keySegments {
		if segment != otherSegments[i] {
			return "", false
		}
	}

	return "/" + strings.Join(otherSegments[len(keySegments):], "/"), true
}

func IgnoreIndex(filesystem fs.FS, index map[string]bool, files bool) (err error) {
	for key, value := range index {
		var matches []string

		if !strings.ContainsAny(key, "*{}") {
			continue
		}

		if matches, err = doublestar.Glob(filesystem, key); err != nil {
			return err
		}

		if len(matches) == 0 {
			delete(index, key)
			continue
		}

		for _, match := range matches {
			var matchInfo fs.FileInfo

			if matchInfo, err = fs.Stat(filesystem, match); err != nil {
				return err
			}

			if !files && !matchInfo.IsDir() {
				continue
			}

			if _, ok := index[match]; !ok {
				index[match] = value
			}

			delete(index, key)
		}
	}

	return nil
}
