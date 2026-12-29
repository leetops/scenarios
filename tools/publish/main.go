// Command publish turns the scenario folders into the JSON files that the web
// and the CLI read: ids.json, index.json and scenarios/<id>.json.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	folders := flag.String("scenarios", "../scenarios", "folder with one folder per scenario")
	out := flag.String("out", "../out", "folder of the generated files, with the previous ones")
	digests := flag.String("digests", "", "JSON file with the digest of each new image, by slug")
	local := flag.Bool("local", false, "build the images on this computer and use them")
	list := flag.Bool("list", false, "only check the scenarios and print their names")
	flag.Parse()

	if *list {
		scenarios, err := load(*folders)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, s := range scenarios {
			fmt.Println(s.Slug)
		}
		return
	}
	if err := run(*folders, *out, *digests, *local); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(folders, out, digestFile string, local bool) error {
	scenarios, err := load(folders)
	if err != nil {
		return err
	}
	images := localImages
	if !local {
		if images, err = publishedImages(out, digestFile); err != nil {
			return err
		}
	}
	files, err := generate(scenarios, out, images)
	if err != nil {
		return err
	}
	if local {
		for _, s := range scenarios {
			fmt.Println("building", s.Slug)
			if err := build(filepath.Join(folders, s.Slug), s.Slug); err != nil {
				return err
			}
		}
	}
	if err := save(out, files); err != nil {
		return err
	}
	fmt.Printf("%d scenarios written to %s\n", len(scenarios), out)
	return nil
}

func build(dir, slug string) error {
	image, err := localImages.scenario(slug, "")
	if err != nil {
		return err
	}
	cmd := exec.Command("docker", "build", "--quiet", "--tag", image, dir) //nolint:gosec // the names are validated
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
