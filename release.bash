#!/bin/bash
set -euo pipefail

REMOTE="${REMOTE:-origin}"
NAME=$(basename "$0")

usage() {
	echo "Usage: $NAME <tag> [message]" >&2
	echo "" >&2
	echo "Examples:" >&2
	echo "	$NAME v1.2.3" >&2
}

if [ "${1:-}" = "" ]; then
	usage
	exit 1
fi

TAG="$1"
MSG="${2:-"Release ${TAG}"}"

# Semantic Versioning 2.0.0 with a "v" prefix, e.g. v1.2.3, v1.2.3-rc.1, v1.2.3+build.5
SEMVER_NUM='(0|[1-9][0-9]*)'
SEMVER_ID='(0|[1-9][0-9]*|[0-9]*[a-zA-Z-][0-9a-zA-Z-]*)'
SEMVER_RE="^v${SEMVER_NUM}\.${SEMVER_NUM}\.${SEMVER_NUM}(-${SEMVER_ID}(\.${SEMVER_ID})*)?(\+[0-9a-zA-Z-]+(\.[0-9a-zA-Z-]+)*)?$"
if ! [[ "${TAG}" =~ ${SEMVER_RE} ]]; then
	echo "$NAME: error: Tag '${TAG}' is not a valid semantic version (vMAJOR.MINOR.PATCH)." >&2
	exit 1
fi

if ! git diff --quiet || ! git diff --cached --quiet; then
	echo "$NAME: error: Working tree is not clean." >&2
	exit 1
fi

if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null; then
	echo "$NAME: error: Tag '${TAG}' exists." >&2
	exit 1
fi

CURRENT_BRANCH="$(git rev-parse --abbrev-ref HEAD)"
if [ "${CURRENT_BRANCH}" != "main" ]; then
	echo "$NAME: error: Wrong branch '${CURRENT_BRANCH}'. Release must be made from 'main' branch." >&2
	exit 1
fi

if ! git fetch --quiet "${REMOTE}" "${CURRENT_BRANCH}"; then
	echo "$NAME: error: Could not fetch '${CURRENT_BRANCH}' from '${REMOTE}'." >&2
	exit 1
fi
LOCAL_HEAD="$(git rev-parse HEAD)"
REMOTE_HEAD="$(git rev-parse FETCH_HEAD)"
if [ "${LOCAL_HEAD}" != "${REMOTE_HEAD}" ]; then
	echo "$NAME: error: Local '${CURRENT_BRANCH}' (${LOCAL_HEAD:0:7}) is not in sync with '${REMOTE}/${CURRENT_BRANCH}' (${REMOTE_HEAD:0:7})." >&2
	echo "$NAME: hint: Run 'git pull --ff-only ${REMOTE} ${CURRENT_BRANCH}' or push your local commits through a pull request." >&2
	exit 1
fi

git tag -a "${TAG}" -m "${MSG}"
git push "${REMOTE}" "refs/tags/${TAG}"

