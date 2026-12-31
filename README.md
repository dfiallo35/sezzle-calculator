# Sezzle calculator

This repository contains the implementation proposal for the Sezzle take-home assignment. The proposed app is a responsive calculator backed by two Go microservices.

## Scope and stack

- React, TypeScript, Vite, and plain CSS for a single page with two operands, an operation selector, and a Calculate button.
- Go with `net/http` and `encoding/json` for addition, subtraction, multiplication, and division.
- Go `testing` and `httptest` for backend tests. Vitest, React Testing Library, and V8 coverage for the frontend.

Calculations are stateless and require no persistence. The four required operations come first. Exponentiation, square root, percentage, and Docker are optional and outside the planned time budget.

## Architecture

The React app sends `POST /api/calculate` to the public API service. The API validates the request and forwards it over HTTP to the calculator service's internal `POST /calculate` endpoint. The calculator service evaluates the operation and returns the result or a calculation error. The two services run as separate Go processes and can be deployed independently.

```text
backend/
  cmd/api/main.go
  cmd/calculator/main.go
  internal/api/
    handler.go
    handler_test.go
    calculator_client.go
  internal/calculator/
    calculate.go
    calculate_test.go
    handler.go
    handler_test.go
frontend/
  src/
    App.tsx
    features/calculator/
      Calculator.tsx
      Calculator.test.tsx
      api.ts
      api.test.ts
      calculator.css
```

**Go.** The API service owns the browser-facing REST contract, including JSON validation and error responses. Its calculator client calls a configurable internal URL with a request timeout. The calculator service owns the arithmetic rules and uses a pure `Calculate(operation, a, b)` function behind its HTTP handler. Both services use the Go standard library and require no database. Arithmetic tests call the function directly. HTTP tests use `httptest` to verify the service boundary.

**React.** `App` renders the calculator feature. `Calculator` owns the two draft strings and the selected operation. It uses a discriminated union for the request state so that pending, success, and error states are mutually exclusive. Form submission trims and validates each operand before converting it to a number. In particular, an empty input must stay distinct from zero. The submit handler calls the typed `calculate` client in `api.ts`, which handles HTTP and response parsing. The form disables submission while a request is pending and clears the previous outcome when the next request starts. [Thinking in React](https://react.dev/learn/thinking-in-react) · [Choosing the State Structure](https://react.dev/learn/choosing-the-state-structure)

The form uses visible labels, supports keyboard submission, announces the result or error, and stacks controls on narrow screens. The development server proxies relative `/api` requests to the public API so the browser can use the same origin as the UI. [Vite server proxy](https://vite.dev/config/server-options#server-proxy)

## Architecture decision

The assessment requires a microservices backend, so the proposal uses two services with distinct responsibilities. The API handles the browser contract and the calculator handles arithmetic.

A single Go service would be sufficient for this project. The calculator has four stateless operations and no data to persist. Splitting it into two services adds a network request, a second process to run, and failure cases to test. Two services satisfy the assessment while keeping the split small.

## API contract

`POST /api/calculate` accepts `Content-Type: application/json`. The required `operation` field accepts `add`, `subtract`, `multiply`, or `divide`. The required `a` and `b` fields are JSON numbers. Subtraction and division use the operands in the order supplied.

```sh
curl -i http://localhost:8080/api/calculate \
  -H 'Content-Type: application/json' \
  --data '{"operation":"divide","a":7,"b":2}'
```

```json
{"result":3.5}
```

Errors from the route use the shape `{"error":{"code":"division_by_zero","message":"Cannot divide by zero."}}`. The frontend uses the error code when it has specific feedback and shows a fallback message for transport or unexpected response errors.

| Status | Response code | When it applies |
| --- | --- | --- |
| 200 | | Calculation succeeded |
| 400 | `invalid_request` | Malformed JSON, extra JSON values, unknown fields, missing or null required fields, or incorrectly typed fields and out-of-range operands |
| 405 | `method_not_allowed` | The route received a non-POST method. Include `Allow: POST` |
| 415 | `unsupported_media_type` | The request did not use JSON |
| 422 | `unsupported_operation` | The request supplied an unknown operation |
| 422 | `division_by_zero` | The divisor was zero, including negative zero |
| 422 | `non_finite_result` | The operation produced a result outside the finite numeric range |
| 502 | `calculator_unavailable` | The API could not reach the calculator service or got an unexpected response |
| 504 | `calculator_timeout` | The calculator service did not respond before the API's timeout |

The JSON decoder must distinguish missing or null operands from zero. The calculator uses Go `float64` and JavaScript numbers, so results have ordinary floating-point precision. This is a general-purpose calculator with no fixed rounding rule.

## Planned local setup

These commands describe the intended workflow once the app is implemented. The delivery README will record the Go and Node versions used for verification. The frontend will commit its npm lockfile.

```sh
# Terminal 1
cd backend
go run ./cmd/calculator
```

```sh
# Terminal 2
cd backend
CALCULATOR_SERVICE_URL=http://127.0.0.1:8081 go run ./cmd/api
```

```sh
# Terminal 3
cd frontend
npm ci
npm run dev
```

Open the Vite URL shown in the terminal. The public API will listen on port `8080`. The calculator service will listen on `127.0.0.1:8081` for local development.

## Verification and coverage

| Area | Cases |
| --- | --- |
| Go calculation | All four operations, zero and negative operands, decimals, division by zero, unsupported operations, and overflow |
| Go HTTP | A successful calculation, valid zero vs. missing or null, wrong JSON types, malformed requests, and status codes and bodies for API errors |
| Service communication | The API forwards operands and operation, returns calculation errors, and handles an unavailable or slow calculator service |
| React form | Valid input submits the right operands and operation, zero is accepted, blank or invalid input blocks submission, the pending state prevents repeat submission, and success or API errors are displayed |
| React API client | Request shape and method, successful JSON, a structured API error, and a network failure |
| Manual check | Run both Go services and the frontend, calculate with the browser and `curl`, then check keyboard use and a narrow viewport |

```sh
# From backend/
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

```sh
# From frontend/
npm run test -- --coverage
npm run build
```

Configure the frontend test script as `vitest run` and enable text and HTML coverage reporters. Record measured coverage for both layers in the delivery README and include the reports with the submission. [Vitest coverage](https://vitest.dev/guide/coverage)

## Codex and Claude Code

Start `codex` or `claude` from the repository root. Both use the project instructions in [AGENTS.md](AGENTS.md), which Claude Code imports through [CLAUDE.md](CLAUDE.md). [Codex project instructions](https://learn.chatgpt.com/docs/agent-configuration/agents-md) · [Claude Code project instructions](https://code.claude.com/docs/en/memory)

Use `$worktree-task <description>` in Codex or `/worktree-task <description>` in Claude Code to carry a task through implementation, verification, commit, and the chosen landing path. The [shared workflow](.claude/skills/worktree-task/SKILL.md) keeps task changes in `.worktrees/` and cleans up after landing. Worktrees require an initial commit on `main`. Pull requests also require a remote and authenticated GitHub access.

## Implementation and delivery

1. Implement and test the two Go services and their HTTP connection. Budget 60 minutes.
2. Build the React form, wire it to the API, and add mobile styling. Budget 55 minutes.
3. Add frontend tests, generate coverage, and smoke-test both services with the frontend. Budget 45 minutes.
4. Verify the setup instructions from a fresh clone and finalize the coverage and prompt records. Budget 20 minutes.

The final submission includes both source trees, tests, coverage, and setup and API instructions. Keep the [AI prompt log](PROMPTS.md) current. Push the finished repo to a Git host and share an accessible link with Sezzle within the requested five-business-day window.
