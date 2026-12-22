# rules_img

This doc discusses how to use Bazel and [`rules_img`](https://github.com/bazel-contrib/rules_img) to build, load, and publish service containers.

## Base Images & Shallow Pulls

Base images are declared directly in [MODULE.bazel](../MODULE.bazel) via `rules_img`'s `pull` repository rule (`use_repo_rule("@rules_img//img:pull.bzl", "pull")`). `rules_img` performs shallow pulls by default, fetching only manifests and image configs until layer blobs are actually needed during `image_load` or `image_push`.

## Cross-Platform Transitions & Running Locally

### Native host execution

Service binaries are defined as standard `go_binary` targets (for example, `//api/internal/helloworld/v1/cmd/helloworld:helloworld`). Running a service natively on the host without Docker or Podman compiles for the host platform:

```bash
bazel run //api/internal/helloworld/v1/cmd/helloworld
```

### Container image platform transition

When building a container image, `image_manifest` sets `platform = "@rules_go//go/toolchain:linux_arm64"` so Bazel automatically transitions both the base image (`@distroless_static`) and the Go binary layer (`image_layer`) to `linux/arm64`. Neither a `.bazelrc` platform override nor a separate `go_cross_binary` target is required, avoiding `exec format error` when running Linux containers locally on macOS.

See [api/internal/helloworld/v1/deployment/ghcr/BUILD.bazel](../api/internal/helloworld/v1/deployment/ghcr/BUILD.bazel) for an example.

### Loading into a local container daemon

Use `image_load` to load an image incrementally into a local container daemon. [.bazelrc](../.bazelrc) defaults `rules_img`'s `load_daemon` to `podman`:

```bash
bazel run //api/internal/helloworld/v1/deployment/ghcr:helloworld_load
```

If using Docker instead of Podman, override the daemon flag:

```bash
bazel run //api/internal/helloworld/v1/deployment/ghcr:helloworld_load --@rules_img//img/settings:load_daemon=docker
```

## Publishing to GHCR

Publishing to GitHub Container Registry is performed via [GitHub Actions](../.github/workflows/ghcr-push.yaml), which authenticates with `docker/login-action` and runs the service's `image_push` target with `--config=release` (`--stamp --workspace_status_command=./scripts/bazel_stamp_vars.sh`):

```bash
bazel run //api/internal/helloworld/v1/deployment/ghcr:helloworld_push --config=release
```

`rules_img` natively expands `{{.STABLE_GIT_COMMIT}}` in both `image_push.tag_list` (`latest` and `<commit-sha>`) and `image_manifest.labels` (`org.opencontainers.image.revision`).

### Single-platform vs. multi-platform GHCR versions

* **Single-platform images** (currently `linux/arm64/v8`) should be pushed by passing the `image_manifest` target directly to `image_push`, rather than wrapping it in an `image_index`. Wrapping a single-platform image in an OCI Image Index causes GHCR to list the child platform manifest as an untagged version alongside the tagged index on every push.
* **Multi-platform images** (if additional architectures such as `linux/amd64` are added in the future) require `image_index`. In that case, untagged child platform manifests in GHCR are expected OCI behavior referenced by digest from the tagged index and must **not** be naively pruned.

## References and links

* [`bazel-contrib/rules_img`](https://github.com/bazel-contrib/rules_img)
* [`rules_img` templating & stamping docs](https://github.com/bazel-contrib/rules_img/blob/main/docs/templating.md)
* [Migration from `rules_oci`](https://github.com/bazel-contrib/rules_img/blob/main/docs/migration-from-rules_oci.md)
