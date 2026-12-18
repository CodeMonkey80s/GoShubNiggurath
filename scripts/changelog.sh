#!/bin/sh
set -eu

numeric_tags() {
	git tag --list 'v*' | sed -n 's/^v\([0-9][0-9]*\)$/\1/p' | sort -n
}

latest=$(numeric_tags | tail -n 1)
pending_version=${CHANGELOG_VERSION:-}

printf '# Changelog\n\n'
printf 'All notable changes to this project are documented here.\n'
printf 'Versions are monotonic integers (v1, v2, ...), newest first.\n\n'

printf '## Unreleased\n\n'
if [ -z "$pending_version" ] && [ -n "$latest" ]; then
	bullets=$(git log --first-parent --no-merges --format='- %s' "v${latest}..HEAD")
	if [ -n "$bullets" ]; then
		printf '%s\n\n' "$bullets"
	fi
fi
if [ -n "$pending_version" ]; then
	printf '## %s - %s\n' "$pending_version" "$(git log -1 --format=%cs HEAD)"
	if [ -n "$latest" ]; then
		bullets=$(git log --first-parent --no-merges --format='- %s' "v${latest}..HEAD")
	else
		bullets=$(git log --first-parent --no-merges --format='- %s' HEAD)
	fi
	if [ -z "$bullets" ]; then
		bullets=$(git log -1 --format='- %s' HEAD)
	fi
	printf '%s\n\n' "$bullets"
fi

for n in $(numeric_tags | sort -nr); do
	tag="v${n}"
	printf '## %s - %s\n' "$tag" "$(git log -1 --format=%cs "$tag")"
	if [ "$n" -gt 1 ]; then
		bullets=$(git log --first-parent --no-merges --format='- %s' "v$((n - 1))..${tag}")
	else
		bullets=$(git log --first-parent --no-merges --format='- %s' "$tag")
	fi
	if [ -z "$bullets" ]; then
		bullets=$(git log -1 --format='- %s' "$tag")
	fi
	printf '%s\n\n' "$bullets"
done
