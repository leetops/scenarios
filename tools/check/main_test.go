package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repository has copies of a real scenario, and one that is not valid.
func repository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, slug := range []string{"one", "two", "bad"} {
		if err := os.CopyFS(filepath.Join(root, "scenarios", slug), os.DirFS("../../scenarios/nginx-wont-start")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(root, "scenarios", "bad", "solution.sh")); err != nil {
		t.Fatal(err)
	}
	return root
}

func diff(changes ...string) string {
	return strings.ReplaceAll(strings.Join(changes, " "), " ", "\x00") + "\x00"
}

func TestRun(t *testing.T) {
	root := repository(t)
	cases := []struct {
		name       string
		diff       string
		maintainer bool
		slugs      []string
		want       string
	}{
		{"nothing", "", false, []string{}, ""},
		{"new scenario", diff("A scenarios/one/scenario.yaml", "A scenarios/one/Dockerfile"), false, []string{"one"}, ""},
		{"two scenarios", diff("M scenarios/one/brief.md", "M scenarios/two/brief.md"), false, nil, "one scenario per pull request"},
		{"two scenarios from a maintainer", diff("M scenarios/one/brief.md", "M scenarios/two/brief.md"), true, []string{"one", "two"}, ""},
		{"workflow", diff("M .github/workflows/publish.yml"), false, nil, "only a maintainer"},
		{"workflow and a line break", diff("M a\n::set-output"), false, nil, `"a\n::set-output"`},
		{"base image from a maintainer", diff("M base/linux/Dockerfile"), true, []string{}, ""},
		{"file next to the scenarios", diff("A scenarios/README.md"), false, nil, "only a maintainer"},
		{"bad name", diff("A scenarios/$(id)/scenario.yaml"), true, nil, "folder name"},
		{"invalid scenario", diff("M scenarios/bad/solution.sh"), false, nil, "solution.sh: missing file"},
		{"retired", diff("D scenarios/old/scenario.yaml"), false, nil, "only a maintainer can retire"},
		{"retired by a maintainer", diff("D scenarios/old/scenario.yaml"), true, []string{}, ""},
		{"renamed", diff("D scenarios/old/scenario.yaml", "A scenarios/one/scenario.yaml"), true, nil, "cannot be renamed"},
		{"damaged list", "A\x00", false, nil, "not valid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			slugs, err := run(strings.NewReader(tc.diff), root, tc.maintainer)
			if tc.want == "" {
				if err != nil || !slices.Equal(slugs, tc.slugs) {
					t.Errorf("got %v, %v", slugs, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want %q", err, tc.want)
			}
		})
	}
}
