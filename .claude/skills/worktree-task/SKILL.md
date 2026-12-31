---
name: worktree-task
description: Carry a task through implementation, testing, and delivery in a dedicated Git worktree. Use when asked to work in a worktree or take a task through commit, pull request, and merge. Start a fresh, independent review for each new PR.
---

# Worktree task

Use one branch and one worktree per task. Keep edits and task commits in that worktree so other sessions can continue using the main checkout.

## 1. Create the worktree

Inspect `git status --short --branch`, `git worktree list`, and `git remote`. Find the primary checkout from the first entry in `git worktree list --porcelain`. Use `<type>/<slug>` for the branch and `.worktrees/<slug>` under the primary checkout for its path. Reuse an existing worktree only if it belongs to this task.

With an `origin` remote, fetch `main` and use `origin/main` as the base. Surface fetch errors before choosing another base. With a local-only repository, use local `main` once it has a commit. On an unborn branch, explain that a first commit is required and use the requested initial setup as the baseline only if the user has authorized committing it. Preserve existing staged and unstaged changes.

```bash
git -C "$repo_root" fetch origin main
git -C "$repo_root" worktree add --no-track -b "$branch" "$worktree" origin/main
```

For a local-only repo, omit the fetch and substitute `main` in the second command. Run task commands from the new worktree. For frontend work, install dependencies there with `npm ci` after the lockfile exists.

## 2. Build and verify

Read `AGENTS.md` and the relevant README sections. Implement the requested behavior and check it through the normal entry points. Ask only about material changes in scope, behavior the proposal leaves open, or actions that require authorization.

Run the relevant checks from `AGENTS.md`. Review the diff and run `git diff --check` for whitespace errors. For proposals and tooling changes, verify the changed docs, paths, and tooling directly. If checks fail, diagnose the cause, fix it, and rerun the relevant suite. If failures persist or predate the task, report the evidence and keep the worktree available for follow-up.

Offer a local preview when a runnable change would benefit from user review. Use available ports, stop the preview processes you started after review, and rerun relevant checks after any follow-up edits.

## 3. Commit and choose how to land

Review `git status` and the diff, stage only task files, and commit on the task branch. Reuse any landing instruction the user already gave. Otherwise present the verification results and ask how to land the change.

- **PR, merge when green.** Push the task branch, open a PR against `main`, and complete the independent review and CI checks before merging.
- **PR, leave open.** Push the task branch, open a PR against `main`, and return the PR link and independent review result.
- **Fast-forward main.** Rebase on the current base, rerun checks if the base moved, and push with `git push origin HEAD:main` when authorized. Retry a rejected push by fetching, rebasing, and retesting. Use a normal fast-forward for local-only landing as well, and check the local main checkout for outstanding changes before updating it.
- **Keep local.** Leave the branch and worktree ready for review.

If no remote is configured, offer the local options. With GitHub, use connected tools or `gh`. Summarize what changed and what passed in the PR.

## 4. Start an independent review after opening the PR

As soon as GitHub returns the new PR, read its actual base and head commit SHAs. Start a new review subagent while CI runs. On Codex, spawn it with `fork_turns: "none"`. On other hosts, use fresh context with no inherited conversation. Use a reviewer that did not work on the implementation. If the host cannot start an isolated reviewer, report that the independent review is pending and leave the PR open.

Give the reviewer the worktree path, PR link, base and head SHAs, and the original request or acceptance criteria. Point it to `AGENTS.md` and `README.md`. Use `git diff <base-sha>...<head-sha>` for the PR diff and `git show <head-sha>:<path>` for supporting files. Run local checks from a clean checkout of the supplied head. Keep the brief free of the implementation transcript, author rationale, and earlier findings. The reviewer can read the PR and CI status. Keep the assignment read-only for tracked files and GitHub. Return the verdict to the parent without posting it.

Ask the reviewer to check the requested behavior, regressions, and whether the tests prove the change. For Go or React changes, use the project checks in `AGENTS.md`. Pay particular attention to the HTTP contract across both services, form validation and accessibility, and CI commands when those areas change. For docs and tooling, check the changed instructions and paths directly.

Return the reviewed head SHA, checks run, and a verdict of **pass**, **pass with notes**, or **changes recommended**. Separate blocking behavior or correctness issues from optional polish. For each blocker, give the file and line, expected and actual behavior, evidence, a concrete fix, and the smallest regression check that would catch it. Put unrelated, pre-existing issues in a separate note. Report missing evidence and pending CI explicitly.

Verify the findings against the PR head. Fix confirmed blockers within the task's scope, rerun the affected checks, and push the fixes. If the base or head changes before delivery, start a fresh review of the new PR diff. Leave the PR open with any unresolved blocker or missing review. Include the verdict and any remaining recommendations in the task summary. Posting a review, requesting changes on GitHub, and merging each require the corresponding user authorization.

## 5. Follow checks through landing

Use the repository's configured CI checks. Confirm the PR head matches the tested commit before accepting the results or merging. Fix failures on the task branch, rerun the relevant checks, push, and watch the new head. Leave the PR open if a required check stays red or the result cannot be verified. If CI is absent, disclose that and confirm the landing decision covers local verification alone.

Use the merge method supported by the repository and verify the resulting PR state or base commit. Follow a deployment through completion when this repository configures one for the change.

## 6. Clean up after landing

Fetch the destination and confirm the task branch is included with `git merge-base --is-ancestor`, or confirm the PR is merged for squash and rebase merges. Exit the worktree, then remove it with `git worktree remove` without forcing. If it has leftover changes, preserve them and report the path. Delete the task branch with `git branch -d`. If local Git cannot recognize a verified remote, squash, or rebase merge, use `git branch -D` only after confirming the landed work and checking that no commits were added to the task branch after landing. Remove the remote task branch only if the authorized landing workflow includes it.

Report what changed, verification results, the commit or PR, and any remaining worktree or branch.
