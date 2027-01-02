#!/usr/bin/env bash
# The merge queue removed a pull request. When the cause is a failed check:
# add the label full-ci (the next run has every suite), start Build and Test
# again on the same commit, and say so in a comment. That new attempt fails at
# once (job changes of build-test.yml): it only takes the green checks away, so
# that the pull request cannot go back into the queue unchanged.
#
# Environment: GH_TOKEN, GITHUB_REPOSITORY, PR (number), HEAD_SHA (head commit
# of the pull request), REASON (the reason of the dequeued event).
set -euo pipefail

repo="$GITHUB_REPOSITORY"
echo "Pull request $PR left the merge queue. Reason: ${REASON:-not given}"
if [ -z "${REASON:-}" ] && [ -f "${GITHUB_EVENT_PATH:-}" ]; then
    echo "Keys of the event: $(jq -r 'keys | join(" ")' "$GITHUB_EVENT_PATH")"
fi

# The reasons that are not a failed check: the user removed it, a conflict,
# the branch rules changed, the queue was cleared. Only a failed check (or a
# check that did not answer in time) needs the full run.
case "${REASON:-}" in
    CI_FAILURE | ci_failure | CI_TIMEOUT | ci_timeout) ;;
    *)
        echo "Not a failed check: nothing to do."
        exit 0
        ;;
esac

gh api -X POST "repos/$repo/issues/$PR/labels" -f 'labels[]=full-ci' >/dev/null
echo "Label full-ci added."

# The newest Build and Test run of the head commit of the pull request.
run=$(gh api "repos/$repo/actions/workflows/build-test.yml/runs?event=pull_request&head_sha=$HEAD_SHA&per_page=20" \
    --jq '[.workflow_runs[] | select(.status == "completed")] | sort_by(.run_started_at) | last | .id // empty')
rerun="No completed run of Build and Test was found for the head commit. Push a commit to start a full run."
again=""
if [ -n "$run" ]; then
    if gh api -X POST "repos/$repo/actions/runs/$run/rerun" >/dev/null; then
        rerun="The checks of this commit are red now, on purpose, so that it cannot go back into the queue as it is. The next push runs every suite."
        again="If the log shows that the failure is not from this change, run every suite again on the same commit: \`gh api -X POST repos/$repo/actions/runs/$run/rerun\`, or \"Re-run all jobs\" on https://github.com/$repo/actions/runs/$run"
    else
        rerun="The new run of Build and Test did not start. Push a commit to start a full run."
    fi
fi
echo "$rerun"

body=$(
    cat <<EOF
The merge queue removed this pull request because a check failed in the queue.

- The label \`full-ci\` is added. $rerun
- Look at the failed job of the queue run before you put this pull request back. If the failure is from this change, or from this change together with a change that merged in the meantime, merge \`main\` into the branch and correct it.${again:+
- $again}
- Turn auto-merge on again only after a full run on this pull request is green. The label goes away then.

---
_Written by the Queue Removal workflow._
EOF
)
gh api -X POST "repos/$repo/issues/$PR/comments" -f body="$body" >/dev/null
echo "Comment added."
