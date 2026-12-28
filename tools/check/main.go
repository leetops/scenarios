// Command check applies the rules of a pull request: what it may change, and
// the format of the scenarios that it changes. It runs nothing from them.
//
// It reads the changes from the standard input, as written by
// "git diff --name-status --no-renames -z", and prints the changed scenarios as
// a JSON list.
package main

import (
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/leetops/cli/scenario"
)

func main() {
	root := flag.String("root", "..", "folder of the repository to check")
	maintainer := flag.Bool("maintainer", false, "allow several scenarios, retired ones and changes in other files")
	flag.Parse()

	slugs, err := run(os.Stdin, *root, *maintainer)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	list, err := json.Marshal(slugs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(list))
}

func run(diff io.Reader, root string, maintainer bool) ([]string, error) {
	data, err := io.ReadAll(diff)
	if err != nil {
		return nil, err
	}
	changed, outside, err := parse(string(data))
	if err != nil {
		return nil, err
	}

	var errs []error
	if !maintainer {
		if len(outside) > 0 {
			errs = append(errs, fmt.Errorf("only a maintainer can change files outside scenarios/<slug>/: %s", quote(outside)))
		}
		if len(changed) > 1 {
			errs = append(errs, fmt.Errorf("change one scenario per pull request: %s", quote(slices.Sorted(maps.Keys(changed)))))
		}
	}

	slugs := []string{}
	added, removed := []string{}, []string{}
	for _, slug := range slices.Sorted(maps.Keys(changed)) {
		dir := filepath.Join(root, "scenarios", slug)
		if _, err := os.Lstat(dir); errors.Is(err, os.ErrNotExist) {
			removed = append(removed, slug)
			continue
		}
		if changed[slug] {
			added = append(added, slug)
		}
		if _, err := scenario.Load(dir); err != nil {
			errs = append(errs, fmt.Errorf("scenarios/%s:\n%w", slug, err))
			continue
		}
		slugs = append(slugs, slug)
	}
	// The folder name decides the number, which must never change.
	if len(removed) > 0 && len(added) > 0 {
		errs = append(errs, fmt.Errorf("a scenario cannot be renamed: %s disappears and %s is new", quote(removed), quote(added)))
	} else if len(removed) > 0 && !maintainer {
		errs = append(errs, fmt.Errorf("only a maintainer can retire a scenario: %s", quote(removed)))
	}
	return slugs, errors.Join(errs...)
}

// parse returns the changed scenarios, and whether each one is new, and the
// changed files that do not belong to a scenario.
func parse(diff string) (changed map[string]bool, outside []string, err error) {
	changed = make(map[string]bool)
	fields := strings.Split(strings.TrimSuffix(diff, "\x00"), "\x00")
	if diff == "" {
		return changed, nil, nil
	}
	if len(fields)%2 != 0 {
		return nil, nil, errors.New("the list of changes is not valid")
	}
	for i := 0; i < len(fields); i += 2 {
		status, name := fields[i], fields[i+1]
		parts := strings.SplitN(name, "/", 3)
		if len(parts) < 3 || parts[0] != "scenarios" {
			outside = append(outside, name)
			continue
		}
		if err := scenario.CheckSlug(parts[1]); err != nil {
			return nil, nil, err
		}
		if _, ok := changed[parts[1]]; !ok {
			changed[parts[1]] = false
		}
		if status == "A" && parts[2] == scenario.ManifestFile {
			changed[parts[1]] = true
		}
	}
	return changed, outside, nil
}

// quote makes names from a pull request safe to print in a log.
func quote(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = fmt.Sprintf("%q", name)
	}
	return strings.Join(quoted, ", ")
}
