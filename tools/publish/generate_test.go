package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/leetops/cli/scenario"
)

const digest = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// folders creates copies of a real scenario with other names.
func folders(t *testing.T, slugs ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, slug := range slugs {
		if err := os.CopyFS(filepath.Join(dir, slug), os.DirFS("../../scenarios/nginx-wont-start")); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func write(t *testing.T, path, data string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func numbers(t *testing.T, out string) map[string]string {
	t.Helper()
	ids := make(map[string]string)
	if err := readJSON(filepath.Join(out, "ids.json"), &ids); err != nil {
		t.Fatal(err)
	}
	return ids
}

func TestPublishTwice(t *testing.T) {
	out := t.TempDir()
	digests := write(t, filepath.Join(t.TempDir(), "d.json"), `{"nginx-wont-start":"`+digest+`","aaa":"`+digest+`"}`)
	if err := run(folders(t, "aaa", "nginx-wont-start"), out, digests, false); err != nil {
		t.Fatal(err)
	}
	if got := numbers(t, out); !maps.Equal(got, map[string]string{"nginx-wont-start": "0001", "aaa": "0002"}) {
		t.Fatalf("unexpected numbers: %v", got)
	}

	// aaa is retired, bbb is new and nginx keeps its image.
	digests = write(t, filepath.Join(t.TempDir(), "d.json"), `{"bbb":"`+digest+`"}`)
	if err := run(folders(t, "bbb", "nginx-wont-start"), out, digests, false); err != nil {
		t.Fatal(err)
	}
	if got := numbers(t, out); !maps.Equal(got, map[string]string{"nginx-wont-start": "0001", "aaa": "0002", "bbb": "0003"}) {
		t.Fatalf("unexpected numbers: %v", got)
	}
	files, err := filepath.Glob(filepath.Join(out, "scenarios", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range files {
		files[i] = filepath.Base(files[i])
	}
	if !slices.Equal(files, []string{"0001.json", "0003.json"}) {
		t.Errorf("unexpected files: %v", files)
	}

	// The CLI must accept what is published.
	data, err := os.ReadFile(filepath.Join(out, "index.json")) //nolint:gosec // test files
	if err != nil {
		t.Fatal(err)
	}
	index, err := scenario.ParseIndex(data)
	if err != nil || len(index.Scenarios) != 2 || index.Scenarios[0].ID != "0001" {
		t.Fatalf("unexpected index: %+v, %v", index, err)
	}
	if data, err = os.ReadFile(filepath.Join(out, "scenarios", "0001.json")); err != nil { //nolint:gosec // test files
		t.Fatal(err)
	}
	if p, err := scenario.ParsePublished(data); err != nil || p.Image != "ghcr.io/leetops/scenarios@"+digest {
		t.Errorf("unexpected scenario: %+v, %v", p, err)
	}
}

// The cluster stays the same until its image changes.
func TestCluster(t *testing.T) {
	in, out := folders(t, "nginx-wont-start"), t.TempDir()
	if err := os.CopyFS(filepath.Join(in, "crash-loop"), os.DirFS("../../scenarios/crash-loop")); err != nil {
		t.Fatal(err)
	}
	digests := func(cluster string) string {
		return write(t, filepath.Join(t.TempDir(), "d.json"), `{"nginx-wont-start":"`+digest+`","crash-loop":"`+digest+`"`+cluster+`}`)
	}
	if err := run(in, out, digests(""), false); err == nil || !strings.Contains(err.Error(), "cluster_image") {
		t.Fatalf("without a cluster: got %v", err)
	}
	first, second := "sha256:"+strings.Repeat("b", 64), "sha256:"+strings.Repeat("c", 64)
	for _, tc := range []struct{ digests, want string }{
		{digests(`,"base/cluster":"` + first + `"`), first},
		{"", first},
		{digests(`,"base/cluster":"` + second + `"`), second},
	} {
		if err := run(in, out, tc.digests, false); err != nil {
			t.Fatal(err)
		}
		for id, want := range map[string]string{"0001": "", "0002": "ghcr.io/leetops/base-kubernetes@" + tc.want} {
			var p scenario.Published
			if err := readJSON(filepath.Join(out, "scenarios", id+".json"), &p); err != nil || p.ClusterImage != want {
				t.Errorf("%s: got %q, %v", id, p.ClusterImage, err)
			}
		}
	}
}

func TestNothingIsWrittenOnError(t *testing.T) {
	invalid := folders(t, "nginx-wont-start", "zzz")
	write(t, filepath.Join(invalid, "zzz", "scenario.yaml"), "schema_version: 1")
	digests := write(t, filepath.Join(t.TempDir(), "d.json"), `{"nginx-wont-start":"latest"}`)
	badIDs := t.TempDir()
	write(t, filepath.Join(badIDs, "ids.json"), `{"a-a":"0001","b-b":"0001"}`)
	for name, tc := range map[string]struct{ in, out, digests, want string }{
		"invalid scenario": {invalid, t.TempDir(), "", "zzz:"},
		"no digest":        {folders(t, "nginx-wont-start"), t.TempDir(), "", "there is no digest"},
		"bad digest":       {folders(t, "nginx-wont-start"), t.TempDir(), digests, "is not a digest"},
		"repeated numbers": {folders(t, "nginx-wont-start"), badIDs, "", "is not valid"},
	} {
		err := run(tc.in, tc.out, tc.digests, false)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v", name, err)
		}
		if _, err := os.Stat(filepath.Join(tc.out, "index.json")); err == nil {
			t.Errorf("%s: files were written", name)
		}
	}
}
