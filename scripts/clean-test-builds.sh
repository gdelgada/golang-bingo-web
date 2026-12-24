#!/usr/bin/env bash
# Deletes the programs stored in GitHub to try pull requests that are already
# merged or closed. It keeps those of open pull requests and of develop.
set -euo pipefail
repo=repos/${GITHUB_REPOSITORY:?}

open=$(gh api --paginate "$repo/pulls?state=open&per_page=100" --jq '.[].number')
artifacts=$(gh api --paginate "$repo/actions/artifacts?per_page=100" \
	--jq '.artifacts[] | "\(.id) \(.name)"')

while read -r id name; do
	# Such as bingo-1.0.0-pr.3.4f94603
	[[ $name =~ ^bingo-.+-pr\.([0-9]+)\.[0-9a-f]{7}$ ]] || continue
	if grep -qx "${BASH_REMATCH[1]}" <<<"$open"; then
		continue
	fi
	echo "Deleting $name"
	gh api --method DELETE "$repo/actions/artifacts/$id"
done <<<"$artifacts"
