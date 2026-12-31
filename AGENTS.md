# Sezzle calculator

[README.md](README.md) is the implementation proposal and source for the API contract, local setup, and verification commands. During the proposal-only stage, check documentation and report which application checks are still pending.

- Preserve the assessment's two Go services. The public API owns HTTP validation and the browser contract. The calculator service owns the arithmetic.
- Keep the backend stateless and use Go's standard library. Keep the React calculator in its feature directory and call the public API through a relative `/api` path.
- For Go changes, run `gofmt` on edited Go files and run `go test ./...` from `backend/`. For frontend changes, run `npm run test -- --coverage` and `npm run build` from `frontend/`. Install frontend dependencies with `npm ci` once the lockfile exists.
- For changes that cross the service boundary, verify the public endpoint with both services running. For UI changes, also check keyboard use and a narrow viewport.
- Record relevant AI prompts in [PROMPTS.md](PROMPTS.md).
- Use `worktree-task` when asked to carry a task through implementation, verification, and delivery in a separate worktree.

## CodeGraph

If the checkout has a `.codegraph/` directory, use `codegraph_explore` or `codegraph explore` before searching or reading files to locate code. Check results against the task worktree if the index belongs to another checkout. If the checkout has no index, skip CodeGraph.
