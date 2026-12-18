Go code analyzer for Kubernetes API deprecation/removal.

`k8sdepr` finds Kubernetes resource APIs in Go code (such as `extensions/v1beta1:Ingress`) that are deprecated
or removed in a target Kubernetes version, and suggests the API to migrate to.
Use it to keep a custom controller or operator working after a cluster upgrade.
To check YAML manifests or cluster resources instead, see [FairwindsOps/pluto](https://github.com/FairwindsOps/pluto).

# Install

The analyzer is work in progress, so install it from the `wip` branch:

```bash
go install github.com/yoichiwo7/k8sdepr@wip
```

# Usage

```bash
# Check the current module against Kubernetes v1.17.0
k8sdepr -targetVersion v1.17.0 ./...
```

`-targetVersion` is required and must be a semantic version.
Add `-ignoreDeprecation` or `-ignoreRemoval` to skip one kind of finding.

```
/tmp/src/services.go:9:10: extensions/v1beta1:DaemonSet is removed. Migrate to apps/v1:DaemonSet. {deprecated=v1.9.0, removed=v1.16.0}
/tmp/src/ingress.go:38:10: extensions/v1beta1:Ingress is deprecated. Migrate to networking.k8s.io/v1beta1:Ingress. {deprecated=v1.14.0, removed=v1.22.0}
```

Code that is not a Go module needs `go mod init` and `go mod vendor` before you run `k8sdepr`.

# Development

Tools and tasks are managed with [mise](https://mise.jdx.dev/).

```bash
mise install    # install the tools locked in mise.lock
mise run lint
mise run test
mise run build
```

After changing `[tools]` in `mise.toml`, run `mise lock` and commit both files.
After changing `uses:` in a workflow, update `.github/workflows/actions.lock` and commit it with the workflow.

```bash
mise run lock:actions    # pin actions and update actions.lock
mise run verify:actions  # check actions.lock without changing files
```

Dependabot updates Go modules and GitHub Actions. It does not update tools in `mise.toml`.
