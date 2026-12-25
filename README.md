# jujubot
A bot to replace a long-time lost friend on a Mattermost server

## How to use

1. Make sure you have Go 1.27 or higher _or_ docker.


1. Create configuration files from the templates:
  ```
  mkdir -p data
  cp config.yaml.template data/config.yaml
  ```
**Note:** Don't forget to update the configuration file to match your environment.

3. Run the bot:
`make`

Ask the bot which build is running with `@jujubot version`.

## Releases

Every push to `master` with a releasable [Conventional Commit](https://www.conventionalcommits.org/)
is released automatically by [semantic-release](https://semantic-release.gitbook.io/)
(`.github/workflows/release.yml`):

| Commit | Release |
|---|---|
| `fix: …` / `fix(deps): …` | patch |
| `feat: …` | minor |
| `feat!: …` or a `BREAKING CHANGE:` footer | major |
| `chore:`, `docs:`, `ci:`, `refactor:`, `test:` | none |

A release publishes, all with the same version `X.Y.Z`:

- git tag `vX.Y.Z` and a GitHub Release with generated notes
- image `ghcr.io/opendwellers/jujubot:X.Y.Z` (also `X.Y` and `X`)
- Helm chart `oci://ghcr.io/opendwellers/charts/jujubot` version `X.Y.Z`, which deploys image `X.Y.Z`

```
helm install jujubot oci://ghcr.io/opendwellers/charts/jujubot --version X.Y.Z
```

The version is injected at build time (`make build VERSION=… COMMIT=…`), and
nothing in the repo stores it: `chart/Chart.yaml` says `0.0.0` on purpose.

## Structure

The entrypoint is in main.go.
The pkg directory contains the config definition and generic functions which are useful for commands processing.

## TODO

* ~~Docker image~~
* ~~Helm chart~~
* ~~Dota mmr command~~
* Reproduce huel cheeky behavior (we're getting there)
