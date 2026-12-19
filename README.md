Go code analyzer for Kubernetes API deprecation/removal.

`k8sdepr` finds Kubernetes resource APIs in Go code (such as `extensions/v1beta1:Ingress`) that are deprecated
or removed in a target Kubernetes version, and suggests the API to migrate to.
Use it to keep a custom controller or operator working after a cluster upgrade.
To check YAML manifests or cluster resources instead, see [FairwindsOps/pluto](https://github.com/FairwindsOps/pluto).

# Install

Install it from the `main` branch:

```bash
go install github.com/yoichiwo7/k8sdepr@main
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
`k8sdepr` reads the Kubernetes API types from your dependencies, so they must resolve. Run `go mod tidy` first if `go build` reports missing modules or `go.sum` entries.
If a dependency cannot be resolved, `k8sdepr` prints the load errors, reports no findings for it and exits with status 1.

# What it checks

`k8sdepr` reports references to Kubernetes API types, such as `v1beta1.Ingress` in a struct field, a variable or a function signature.
It finds the referenced type from Go type information, so import aliases, dot imports and variable names do not change the result.

It checks the packages that define the APIs served by kube-apiserver itself:

- `k8s.io/api/...` for built-in resources
- `k8s.io/apiextensions-apiserver/pkg/apis/...` for `CustomResourceDefinition`
- `k8s.io/kube-aggregator/pkg/apis/...` for `APIService`

The apiVersion comes from the package's `GroupName` constant and package name (such as `rbac.authorization.k8s.io/v1alpha1`).
It is checked against the deprecation data in `pkg/version`.

It does not check:

- client-go calls such as `clientset.ExtensionsV1beta1().Ingresses()`
- apiVersion or GroupVersionKind strings, including unstructured objects
- types of CRDs that other projects define
- YAML manifests (use pluto)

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
