#!/bin/bash

st_build() {
	go build -o sndtool ./cmd/
}

st_format() {
	gofmt -s -w .
}

# --- Release -------------------------------------------------------------------
#
# Releasing is two steps:
#
#   1. move the CHANGELOG.md "## Unreleased" entries under a
#      "## vX.Y.Z (<date>)" heading and commit it to main
#   2. st_tag
#
# Pushing the tag starts the Release workflow (.github/workflows/release.yml),
# which builds the binaries and publishes the GitHub release. The release notes
# come from the CHANGELOG.md section for the version being tagged.

# Read the version to release out of CHANGELOG.md.
#
# The version is the first numbered section. Entries still sitting under
# Unreleased mean the release commit that moves them under a version heading
# has not been written yet, so there is nothing to tag.
_st_release_version() {
	if ! grep -q '^## Unreleased' CHANGELOG.md; then
		echo "no Unreleased section in CHANGELOG.md" >&2
		return 1
	fi

	PENDING=$(sed -n '/^## Unreleased/,/^## v[0-9]/p' CHANGELOG.md |
		sed '1d;$d' | tr -d '[:space:]')
	if [ -n "$PENDING" ]; then
		echo "CHANGELOG.md has entries under Unreleased; give them a version heading first" >&2
		return 1
	fi

	VERSION=$(grep -m1 -oE '^## v[0-9]+\.[0-9]+\.[0-9]+' CHANGELOG.md | sed 's/^## //')
	if [ -z "$VERSION" ]; then
		echo "no released version section in CHANGELOG.md" >&2
		return 1
	fi

	printf '%s\n' "$VERSION"
}

# Everything st_tag does while sitting on main. Split out so the caller
# restores the original branch on every exit path, success or not.
_st_tag_on_main() {
	git merge --ff-only origin/main || return 1

	TAG="$(_st_release_version)" || return 1

	if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
		echo "tag $TAG already exists locally" >&2
		return 1
	fi
	if git ls-remote --exit-code --tags origin "refs/tags/$TAG" >/dev/null 2>&1; then
		echo "tag $TAG already exists on origin" >&2
		return 1
	fi

	git tag "$TAG" || return 1
	if ! git push origin "$TAG"; then
		git tag -d "$TAG"
		return 1
	fi

	echo "=== tagged and pushed $TAG ==="
}

# Tag the version named at the top of CHANGELOG.md on main and push the tag.
st_tag() {
	if ! (git diff --quiet && git diff --cached --quiet); then
		echo "st_tag: uncommitted changes; commit or stash them first" >&2
		return 1
	fi

	BRANCH=$(git symbolic-ref --quiet --short HEAD)
	if [ -z "$BRANCH" ]; then
		echo "st_tag: HEAD is detached; check out a branch first" >&2
		return 1
	fi

	# Not --tags: a stale local tag that disagrees with origin makes git exit
	# nonzero even though the fetch did its job. Nothing here reads local tag
	# refs for the origin-side check, so only origin/main needs updating.
	git fetch origin || return 1
	git checkout main || return 1

	_st_tag_on_main
	RC=$?

	git checkout "$BRANCH" || return 1
	return $RC
}
