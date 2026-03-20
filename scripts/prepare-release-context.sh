#!/usr/bin/env bash
set -euo pipefail

release_tag="${1:?release tag is required}"
previous_tag="${2:-}"
target_rev="${3:-HEAD}"

if ! [[ "${release_tag}" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "release tag must match vX.Y.Z" >&2
  exit 1
fi

repo_root="$(git rev-parse --show-toplevel)"
cd "${repo_root}"

target_sha="$(git rev-parse "${target_rev}")"
repo_slug="$(
  git remote get-url origin \
    | sed -E 's#^git@github.com:#https://github.com/#; s#\.git$##; s#^https://github.com/##'
)"
generated_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

if [[ -n "${previous_tag}" ]]; then
  compare_url="https://github.com/${repo_slug}/compare/${previous_tag}...${release_tag}"
  commit_range="${previous_tag}..${target_sha}"
  diff_base="${previous_tag}"
else
  empty_tree="$(git hash-object -t tree /dev/null)"
  compare_url=""
  commit_range="${target_sha}"
  diff_base="${empty_tree}"
fi

previous_release_body=""
if [[ -n "${previous_tag}" ]] && command -v gh >/dev/null 2>&1; then
  previous_release_body="$(gh release view "${previous_tag}" --json body --jq '.body' 2>/dev/null || true)"
fi

cat <<EOF
# Release authoring context

- Repository: ${repo_slug}
- Generated at: ${generated_at}
- Target release tag: ${release_tag}
- Target revision: ${target_sha}
- Previous stable release: ${previous_tag:-none}
- Compare URL: ${compare_url:-not applicable}

## Hard requirements

- Produce factual release notes only from the supplied context.
- Keep the release title exactly equal to the release tag, for example \`v0.0.1\`.
- Treat this repository as an English-language public open-source project.
- Mention tests and automation only when they are explicitly present in the context.
- Mention the compare URL as the final \`Full Changelog\` line when available.

## Repository overview

EOF

cat README.md

echo
echo "## Previous stable release notes"
echo

if [[ -n "${previous_release_body}" ]]; then
  printf '%s\n' "${previous_release_body}"
else
  echo "No previous release body available."
fi

echo
echo "## Current repository file list"
echo
git ls-tree -r --name-only "${target_sha}"

echo
echo "## Commit shortlog"
echo
if [[ -n "${previous_tag}" ]]; then
  git shortlog -sne "${commit_range}" || true
else
  git shortlog -sne --all || true
fi

echo
echo "## Commit log"
echo
if [[ -n "${previous_tag}" ]]; then
  git log --reverse --date=short --pretty=format:'- %h %ad %s (%an)' "${commit_range}"
else
  git log --reverse --date=short --pretty=format:'- %h %ad %s (%an)' "${target_sha}"
fi

echo
echo
echo "## Changed files"
echo
if [[ -n "${previous_tag}" ]]; then
  git diff --name-status --find-renames "${previous_tag}" "${target_sha}"
else
  git diff --name-status --find-renames "${diff_base}" "${target_sha}"
fi

echo
echo "## Diff stat"
echo
if [[ -n "${previous_tag}" ]]; then
  git diff --stat --find-renames "${previous_tag}" "${target_sha}"
else
  git diff --stat --find-renames "${diff_base}" "${target_sha}"
fi

echo
echo "## Full unified diff"
echo
echo '```diff'
if [[ -n "${previous_tag}" ]]; then
  git diff --find-renames --find-copies --submodule=diff "${previous_tag}" "${target_sha}"
else
  git diff --find-renames --find-copies --submodule=diff "${diff_base}" "${target_sha}"
fi
echo '```'
