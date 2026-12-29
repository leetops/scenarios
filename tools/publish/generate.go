package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/leetops/cli/scenario"
)

// launch gives the first numbers to the scenarios of the first release, in
// this order. Later ones are numbered by name within each publication.
var launch = []string{
	"nginx-wont-start",
	"disk-full",
	"its-always-dns",
	"bad-gateway",
	"expired-certificate",
}

var digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// load reads every scenario folder, sorted by name.
func load(dir string) ([]*scenario.Folder, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var folders []*scenario.Folder
	var errs []error
	for _, entry := range entries {
		f, err := scenario.Load(filepath.Join(dir, entry.Name()))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s:\n%w", entry.Name(), err))
			continue
		}
		folders = append(folders, f)
	}
	return folders, errors.Join(errs...)
}

// clusterFile keeps the image of the cluster, for the publications that do not
// change it.
const clusterFile = "cluster.json"

type cluster struct {
	Image string `json:"image"`
}

// imageSource finds the images of the scenarios.
type imageSource struct {
	scenario func(slug, id string) (string, error)
	cluster  string
}

var localImages = imageSource{
	scenario: func(slug, _ string) (string, error) { return scenario.LocalImage(slug), nil },
	cluster:  scenario.ClusterImage,
}

// publishedImages uses the new digests, and keeps the image of the previous
// publication for the other scenarios.
func publishedImages(out, digestFile string) (images imageSource, err error) {
	digests := make(map[string]string)
	if digestFile != "" {
		if err := readJSON(digestFile, &digests); err != nil {
			return images, err
		}
	}
	var last cluster
	if err := readJSON(filepath.Join(out, clusterFile), &last); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return images, err
	}
	images.cluster = last.Image
	if digest, ok := digests["base/cluster"]; ok {
		images.cluster = "ghcr.io/leetops/base-kubernetes@" + digest
	}
	images.scenario = func(slug, id string) (string, error) {
		if digest, ok := digests[slug]; ok {
			if !digestPattern.MatchString(digest) {
				return "", fmt.Errorf("%s: %q is not a digest", slug, digest)
			}
			return "ghcr.io/leetops/scenarios@" + digest, nil
		}
		var previous scenario.Published
		err := readJSON(filepath.Join(out, "scenarios", id+".json"), &previous)
		if errors.Is(err, fs.ErrNotExist) || err == nil && previous.Slug != slug {
			return "", fmt.Errorf("%s: there is no digest for a new scenario", slug)
		}
		return previous.Image, err
	}
	return images, nil
}

// assign gives the next numbers to the new scenarios. Numbers are never changed
// or reused, not even when a scenario is retired.
func assign(ids map[string]string, slugs []string) error {
	last := 0
	taken := make(map[string]bool)
	for slug, id := range ids {
		n, err := strconv.Atoi(id)
		if err != nil || !scenario.IsID(id) || taken[id] {
			return fmt.Errorf("ids.json: the number %q of %s is not valid", id, slug)
		}
		taken[id] = true
		last = max(last, n)
	}
	first := slices.DeleteFunc(slices.Clone(launch), func(s string) bool { return !slices.Contains(slugs, s) })
	for _, slug := range append(first, slugs...) {
		if _, ok := ids[slug]; !ok {
			last++
			ids[slug] = fmt.Sprintf("%04d", last)
		}
	}
	if last > 9999 {
		return errors.New("ids.json: there are no numbers left")
	}
	return nil
}

// generate returns the content of every file, by path. Nothing is written if a
// scenario is not valid, so the previous publication stays as it was.
func generate(folders []*scenario.Folder, out string, images imageSource) (map[string][]byte, error) {
	ids := make(map[string]string)
	if err := readJSON(filepath.Join(out, "ids.json"), &ids); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	slugs := make([]string, len(folders))
	for i, f := range folders {
		slugs[i] = f.Slug
	}
	if err := assign(ids, slugs); err != nil {
		return nil, err
	}

	values := map[string]any{"ids.json": ids}
	if images.cluster != "" && images.cluster != scenario.ClusterImage {
		values[clusterFile] = cluster{images.cluster}
	}
	index := scenario.Index{Scenarios: []scenario.Entry{}}
	for _, f := range folders {
		id := ids[f.Slug]
		image, err := images.scenario(f.Slug, id)
		if err != nil {
			return nil, err
		}
		p := scenario.Publish(f, id, image)
		if p.ClusterImage != "" {
			p.ClusterImage = images.cluster
		}
		if err := p.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Slug, err)
		}
		values["scenarios/"+id+".json"] = p
		index.Scenarios = append(index.Scenarios, p.Entry())
	}
	slices.SortFunc(index.Scenarios, func(a, b scenario.Entry) int {
		if a.ID < b.ID {
			return -1
		}
		return 1
	})
	values["index.json"] = index

	files := make(map[string][]byte)
	for name, value := range values {
		data, err := scenario.Encode(value)
		if err != nil {
			return nil, err
		}
		files[name] = data
	}
	return files, nil
}

// save writes the files and removes the ones of retired scenarios.
func save(out string, files map[string][]byte) error {
	if err := os.MkdirAll(filepath.Join(out, "scenarios"), 0o755); err != nil { //nolint:gosec // public files
		return err
	}
	old, err := filepath.Glob(filepath.Join(out, "scenarios", "*.json"))
	if err != nil {
		return err
	}
	for _, path := range old {
		if _, ok := files["scenarios/"+filepath.Base(path)]; !ok {
			if err := os.Remove(path); err != nil {
				return err
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := os.WriteFile(filepath.Join(out, filepath.FromSlash(name)), files[name], 0o644); err != nil { //nolint:gosec // public files
			return err
		}
	}
	return nil
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path) //nolint:gosec // the path comes from the person who runs it
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
