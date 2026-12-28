# Contributing a scenario

A good scenario is a small incident that could happen at work, with one root cause and a lesson that is worth remembering.

## Before you start

- Install Docker, Go and the [CLI](https://github.com/leetops/cli#install), and build the base image: `docker build --tag ghcr.io/leetops/base-linux:1 base/linux`.
- Play one or two of the existing scenarios.

## Write it

1. Create the folder: `leetops new scenarios/<slug>`. The slug has 3 to 60 lowercase letters, digits and hyphens. It cannot change after it is published, because it decides the number of the scenario.
2. Edit the files. The folder that you get already works, so you can change it step by step.
3. Run `leetops test scenarios/<slug>` until it passes, and play it with `leetops start ./scenarios/<slug>`.
4. Open a pull request with that folder only.

| File | What to write |
|---|---|
| `scenario.yaml` | Title, checks, hints and the root cause question. Put your GitHub user name in `author` to get credit on the scenario page |
| `brief.md` | What the player sees and what they must achieve. Not what is wrong |
| `Dockerfile` | The healthy system first, then the fault |
| `break.sh` | The fault. If it lives in a running process, create it in a start script instead, as `disk-full` does |
| `solution.sh` | The fix that you expect, used only by the tests |
| `postmortem.md` | What happened, how to see it, the fix and how to prevent it |

Do not write a number or an image name: both are assigned when the scenario is published.

A Spanish translation is welcome but optional. It needs `scenario.es.yaml`, `brief.es.md` and `postmortem.es.md`. Look at `scenarios/nginx-wont-start` for the format.

## Checks and hints

- A check says what must work, not why it fails.
- Check the result, not the steps, so that any good fix passes. Add checks that reject the bad ones, like deleting data or opening permissions to everyone.
- The first hint says where to look, and the last one almost gives the answer.
- The root cause options must be believable. Someone who fixed the system by luck should have doubts.

## Rules

The pull request check applies these rules:

- The scenario fails when it starts and passes after `solution.sh`, twice.
- It works with the limits of the CLI: no privileges, 512 MB of memory, 1 CPU, 256 processes and a 64 MB `/dev/shm`.
- Base images: `ghcr.io/leetops/base-linux`, or an official `debian`, `python`, `node`, `nginx`, `postgres` or `redis` image with a tag.
- The Dockerfile uses only `FROM`, `RUN`, `COPY`, `ENV`, `WORKDIR`, `USER`, `EXPOSE`, `CMD` and `ENTRYPOINT`, without `RUN` options, heredocs or parser directives.
- Text files only, up to 50 files and 1 MB. Every file is either in the table above or copied by the Dockerfile.

A maintainer also reads every file before merging:

- No downloads other than packages of the distribution, and no dependency on external services while playing.
- No real credentials, customer data or company names.

## Licences

By opening a pull request you accept that your code is published under the [MIT licence](LICENSE), and your briefs, hints and postmortems under [CC BY 4.0](LICENSE-CONTENT). Submit only work that is yours or that these licences allow.
