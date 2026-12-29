# LeetOps Scenarios

Community troubleshooting scenarios for [LeetOps](https://github.com/leetops). Each one is a small, reproducible incident packaged as a Docker image, played locally with the [LeetOps CLI](https://github.com/leetops/cli).

> **Status:** pre-beta, under active development on the `beta` branch. The first five scenarios are published. The format may change before the first release.

## Play them

Install the [CLI](https://github.com/leetops/cli#install), then run `leetops list` and `leetops start 0001`. It downloads the published scenarios.

## Build them on your computer

To play a scenario that you are writing or changing, build the catalog from this repository. It needs Docker, Go 1.27.5 or later and the CLI.

```sh
git clone --branch beta https://github.com/leetops/scenarios.git
cd scenarios
docker build --tag ghcr.io/leetops/base-linux:1 base/linux
go run -C tools ./publish -local
export LEETOPS_CATALOG="$PWD/out"

leetops list
leetops start 0001
```

`go run` builds every scenario and writes the catalog to `out/`. Run it again after a change. To go back to the published scenarios, run `unset LEETOPS_CATALOG`.

## Layout of a scenario

```
scenarios/<slug>/
├── scenario.yaml    # metadata, checks, hints and root cause question
├── brief.md         # incident brief shown to the player
├── Dockerfile       # environment
├── break.sh         # introduces the fault while the image is built
├── solution.sh      # reference fix, used only by tests
└── postmortem.md    # reference write-up, shown after solving
```

The folder name (slug) identifies the scenario. Its number is assigned when it is published, and never changes.

To write your own, read [CONTRIBUTING](CONTRIBUTING.md).

## Rules for a scenario

- It must fail its checks when it starts and pass them after `solution.sh` runs.
- It must be deterministic and work without external services.
- It must not need privileged containers or host networking.
- It must not contain real credentials or customer data.
- It is in English: briefs, hints, postmortems, code and documentation. A Spanish translation is optional, in files that end in `.es.md` and `.es.yaml`.

## How it is published

Every merge to `main` runs the publish workflow. It builds and signs the images that changed, assigns the numbers of the new scenarios, and publishes the JSON files that the CLI and the web read. The numbers are kept in `ids.json`, on the `published` branch, and are never changed or reused.

## Licence

Code is under the [MIT licence](LICENSE). Briefs, hints and postmortems are under [CC BY 4.0](LICENSE-CONTENT).
