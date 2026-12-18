Go code analyzer for Kubernetes API deprecation/removal.

# Overview

As Kubernetes version goes up, the resource API such as `apps/v1beta2:Deployment` will be deprecated/removed.
If you are developing or using custom Kubernetes controller/operator, you need to track API deprecation/removal
to ensure the controller/operator works correctly even after upgrading the Kubernetes cluster to new version.

`k8sdepr` detects these API deprecation/removal in Go codes; based on the specified target Kubernetes version.

- Detects resource API deprecation/removal based on target Kubernetes version.
- Allows to set target Kubernetes version via CLI parameter.
- Suggests replacement API for deprecated/removed API.

If you are interested in detecting API deprecation/removal in YAML manifests and Kubernetes cluster resources, then check follwing tools:

- [FairwindsOps/pluto](https://github.com/FairwindsOps/pluto)

# Install

The analyzer is work in progress. You need to specify wip branch as following:

```
go get -u github.com/yoichiwo7/k8sdepr@wip
```

# Usage

- `-targetVersion` flag must be set. The value must follow semantic version. (ex. `v1.16.0`)

```
k8sdepr -targetVersion VERSION [-ignoreDeprecation] [-ignoreRemoval] [package]

Flags:
  -targetVersion string
        target semantic version of the Kubernetes (ex. v1.16.0)
  -ignoreDeprecation
        ignore deprecation detection
  -ignoreRemoval
        ignore removal detection
```

# Example

Run the analyzer command on target source directory. As described in previous section, `-targetVersion` must be set with valid semantic version.

```bash
# Check codes in current directory against Kubernetes v1.17.0
k8sdepr -targetVersion v1.17.0 ./...
```

If the analyzer detects API deprecation or removal, it will prints message like following.

```
/tmp/src/services.go:9:10: extensions/v1beta1:DaemonSet is removed. Migrate to apps/v1:DaemonSet. {deprecated=v1.9.0, removed=v1.16.0} 
/tmp/src/ingress.go:38:10: extensions/v1beta1:Ingress is deprecated. Migrate to networking.k8s.io/v1beta1:Ingress. {deprecated=v1.14.0, removed=v1.22.0}
```

## Check Non-Module Codes

If you want to check non-module codes, you must setup go module and sync vendor directory first.
The following example shows how to check these code by using old version of `spotahome/redis-operator` which has some deprecated/removed APIs.

```bash
# Get redis-operator (specify version that has some removed APIs)
git clone -b 0.5.0 --depth=1 https://github.com/spotahome/redis-operator
cd redis-operator

# Setup go module
go mod init github.com/spotahome/redis-operator

# Sync vendor directory
go mod vendor

# Check against v1.15.0 -> Detects lots of API deprecation
k8sdepr -targetVersion v1.15.0 ./...

# Check against v1.16.0 -> Detects lots of API removal
k8sdepr -targetVersion v1.16.0 ./...
```

# Development

Development tools and tasks are managed with [mise](https://mise.jdx.dev/).

```bash
# Install tools pinned in mise.toml, exactly as recorded in mise.lock
mise install

# Run lint / test / build
mise run lint      # lint:go + lint:actions
mise run test
mise run build

# Lint GitHub Actions workflows and .github/workflows/actions.lock
mise run lint:actions
```

Tool versions, download URLs and checksums are locked in `mise.lock`, and `locked = true` makes mise
install only what it records. After changing `[tools]` in `mise.toml`, run `mise lock` and commit both files.

GitHub Actions dependencies are locked to commits in `.github/workflows/actions.lock`
([workflow dependency lockfiles](https://docs.github.com/en/actions/concepts/security/workflow-dependency-lockfiles)).
After adding a workflow or changing any `uses:`, update the lockfile and commit it with the workflows.
`gh-actions-lock` reads your `gh` login or `GH_TOKEN`.

```bash
mise run lock:actions    # pin actions and update actions.lock
mise run verify:actions  # check actions.lock without changing files
```

Dependabot (`.github/dependabot.yml`) opens weekly pull requests for Go modules and GitHub Actions,
waiting 7 days after a release before proposing it. Action updates also update `actions.lock`.
Dependabot does not update tools in `mise.toml`; bump them by hand and refresh `mise.lock`:

```bash
mise outdated --bump   # list newer tool versions
# edit the versions under [tools] in mise.toml
mise lock              # record the new versions and checksums in mise.lock
mise install           # then commit mise.toml and mise.lock together
```
