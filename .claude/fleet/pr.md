# Pull request rules

`develop` requires the `shipyard/changelog-line` check. It fails a PR whose body has no `Changelog:` line, unless the PR touches only the paths `notShipped` lists in `.github/shipyard.yml`.

A PR that changes a shipped path carries one `Changelog:` line in its body: one or two sentences, in plain English, saying what a person who installs the provider gets. It is the change's entry for the release. `docs/` ships (the Terraform Registry shows it from the release), so a docs change needs the line too.

A PR that touches only `.github/`, `scripts/`, `Makefile` or `build.sh` ships nothing and needs no line.

Fleet's opener and its body lint cannot tell which paths a PR touches, so they ask for the line on every PR. A PR that ships nothing writes a line saying so (`Changelog: No change to the provider.`). They refuse a body with no line under the rule below.

- requires: Changelog line = ^Changelog: \S
