# LeetOps Scenarios

Community troubleshooting scenarios for [LeetOps](https://github.com/leetops). Each one is a small, reproducible incident packaged as a Docker image, played locally with the [LeetOps CLI](https://github.com/leetops/cli).

> **Status:** pre-beta, under active development on the `beta` branch. The format may change before the first release.

## Planned scenario layout

```
scenarios/<slug>/
├── scenario.yaml    # metadata, checks, hints and root cause question
├── brief.md         # incident brief shown to the player
├── Dockerfile       # environment
├── break.sh         # introduces the fault
├── solution.sh      # reference fix, used only by tests
└── postmortem.md    # reference write-up, shown after solving
```

## Rules for a scenario

- It must fail its checks when it starts and pass them after `solution.sh` runs.
- It must be deterministic and work without external services.
- It must not need privileged containers or host networking.
- It must not contain real credentials or customer data.

The folder name (slug) identifies the scenario. Its number is assigned when it is published.

Everything is written in English first: briefs, hints, postmortems, code and documentation. Spanish translations come later.

## Licence

Code is under the [MIT licence](LICENSE). Briefs, hints and postmortems are under [CC BY 4.0](LICENSE-CONTENT).
