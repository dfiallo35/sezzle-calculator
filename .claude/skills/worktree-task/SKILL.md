---
name: worktree-task
description: Carry a task from description through implementation, testing, and delivery in a dedicated Git worktree. Use when asked to work in a worktree or take a task through commit, pull request, and merge.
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

- **PR, merge when green.** Push the task branch, open a PR against `main`, and follow the checks through merge.
- **PR, leave open.** Push the task branch and return the PR link for review.
- **Fast-forward main.** Rebase on the current base, rerun checks if the base moved, and push with `git push origin HEAD:main` when authorized. Retry a rejected push by fetching, rebasing, and retesting. Use a normal fast-forward for local-only landing as well, and check the local main checkout for outstanding changes before updating it.
- **Keep local.** Leave the branch and worktree ready for review.

If no remote is configured, offer the local options. With GitHub, use connected tools or `gh`. Summarize what changed and what passed in the PR.

## 4. Follow checks through landing

Use the repository's configured CI checks. Confirm the PR head matches the tested commit before accepting the results or merging. Fix failures on the task branch, rerun the relevant checks, push, and watch the new head. Leave the PR open if a required check stays red or the result cannot be verified. If CI is absent, disclose that and confirm the landing decision covers local verification alone.

Use the merge method supported by the repository and verify the resulting PR state or base commit. Follow a deployment through completion when this repository configures one for the change.

## 5. Clean up after landing

Fetch the destination and confirm the task branch is included with `git merge-base --is-ancestor`, or confirm the PR is merged for squash and rebase merges. Exit the worktree, then remove it with `git worktree remove` without forcing. If it has leftover changes, preserve them and report the path. Delete the task branch with `git branch -d`. If local Git cannot recognize a verified remote, squash, or rebase merge, use `git branch -D` only after confirming the landed work and checking that no commits were added to the task branch after landing. Remove the remote task branch only if the authorized landing workflow includes it.

Report what changed, verification results, the commit or PR, and any remaining worktree or branch.
