#!/usr/bin/env bash
set -euo pipefail

upstream=$1
shift
original=$(git rev-parse HEAD)
tag=$(gh api "repos/$upstream/releases/latest" --jq .tag_name)
git check-ref-format "refs/tags/$tag"
git fetch --no-tags "https://github.com/$upstream.git" "refs/tags/$tag"
release=$(git rev-parse 'FETCH_HEAD^{commit}')

if git merge-base --is-ancestor "$release" "$original"; then
  printf 'Already includes %s\n' "$tag"
  exit 0
fi

git merge-base "$original" "$release" >/dev/null

if ! git merge --no-ff --no-commit "$release"; then
  git rev-parse --verify MERGE_HEAD >/dev/null
fi

# CI belongs to the fork. Upstream workflow definitions may publish or deploy.
git restore --source="$original" --staged --worktree -- .github/workflows
if [[ -n $(git diff --name-only --diff-filter=U) ]]; then
  git diff --name-only --diff-filter=U
  exit 1
fi

if ! git diff --cached --quiet "$original" -- "$@"; then
  echo 'Upstream changes touch protected fork assets:'
  git diff --cached --name-status "$original" -- "$@"
  exit 1
fi

git -c core.whitespace=-blank-at-eol,-blank-at-eof,-space-before-tab diff --cached --check
git commit -m "chore: sync upstream $tag"
printf 'candidate=%s\n' "$(git rev-parse HEAD)" >> "$GITHUB_OUTPUT"
