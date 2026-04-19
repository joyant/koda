# Releasing Koda

## Pre-release Checklist

- Ensure CI is green on the default branch
- Review `CHANGELOG.md` and move notable changes out of `Unreleased`
- Confirm `README.md`, `README_CN.md`, and `CONTRIBUTING.md` still match the current setup
- Run `go test ./...` in a clean Go 1.24 environment
- Verify no secrets, local config, or generated artifacts are included in the release commit

## Release Steps

1. Create a release commit if documentation or changelog updates are needed.
2. Tag the release using semantic versioning, for example `v1.0.0`.
3. Push the tag and publish release notes on GitHub.
4. Highlight any breaking changes, migration notes, and required configuration changes.

## Post-release

- Verify the tag is available publicly
- Confirm Go package documentation and module metadata resolve correctly
- Monitor issues for regressions introduced by the release
