# Sezzle calculator

This calculator supports addition, subtraction, multiplication, division, exponentiation, square root, and percentage. A React page calls a public Go API, which forwards each calculation to a separate Go service.

## Scope and stack

- React, TypeScript, Vite, and plain CSS for a single page with one or two operands, an operation selector, and a Calculate button.
- Go with `net/http`, `encoding/json`, and the standard `math` package.
- Go `testing` and `httptest` for backend tests. Vitest, React Testing Library, and V8 coverage for the frontend.
- A multi-stage Dockerfile and Docker Compose for running the site and both Go services together.

Calculations are stateless.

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
  internal/calcwire/json.go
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

The assessment requires a microservices backend. The API handles the browser contract and the calculator handles arithmetic.

A single Go service would be sufficient for stateless arithmetic. Splitting the API contract and arithmetic into two services adds a network request and a second process, so each service has a narrow responsibility and can be tested independently.

## API contract

`POST /api/calculate` accepts `Content-Type: application/json`. Every request includes an `operation` and a numeric `a`. Include a numeric `b` for binary operations and omit it for square root.

| Operation | Result | Example operands |
| --- | --- | --- |
| `add` | `a + b` | `a=7, b=2` gives `9` |
| `subtract` | `a − b` | `a=7, b=2` gives `5` |
| `multiply` | `a × b` | `a=7, b=2` gives `14` |
| `divide` | `a ÷ b` | `a=7, b=2` gives `3.5` |
| `power` | `a` raised to `b` | `a=2, b=8` gives `256` |
| `sqrt` | Nonnegative square root of `a` | `a=81` gives `9` |
| `percentage` | `a` percent of `b` | `a=15, b=200` gives `30` |

```sh
curl -i http://localhost:8080/api/calculate \
  -H 'Content-Type: application/json' \
  --data '{"operation":"divide","a":7,"b":2}'
```

```json
{"result":3.5}
```

```sh
curl -i http://localhost:8080/api/calculate \
  -H 'Content-Type: application/json' \
  --data '{"operation":"sqrt","a":81}'
```

```json
{"result":9}
```

When a power overflows to infinity or underflows to zero, the response uses a string to retain its magnitude. For `{"operation":"power","a":2,"b":5000}`, the response is `{"scientific_result":"1.41246703214e+1505"}`. The coefficient has up to 12 significant digits. Finite results in the numeric range still use `result` as a JSON number.

Errors from the route use the shape `{"error":{"code":"division_by_zero","message":"Cannot divide by zero."}}`. The frontend uses the error code when it has specific feedback and shows a fallback message for transport or unexpected response errors.

| Status | Response code | When it applies |
| --- | --- | --- |
| 200 | | Calculation succeeded |
| 400 | `invalid_request` | Malformed JSON, extra JSON values, unknown or repeated fields, missing or null required fields, a `b` field for square root, incorrectly typed fields, operands that overflow `float64`, or a body over 4 KiB |
| 405 | `method_not_allowed` | The route received a non-POST method. Include `Allow: POST` |
| 415 | `unsupported_media_type` | The request did not use JSON |
| 422 | `unsupported_operation` | The request supplied an unknown operation |
| 422 | `division_by_zero` | The divisor was zero, including negative zero |
| 422 | `invalid_operation_domain` | Square root of a negative number, a negative base with a fractional exponent, or zero raised to a negative exponent |
| 422 | `non_finite_result` | The operation produced a result outside the finite numeric range |
| 502 | `calculator_unavailable` | The API could not reach the calculator service or got an unexpected response |
| 504 | `calculator_timeout` | The calculator service did not respond before the API's timeout |

The JSON decoder distinguishes missing or null operands from zero. The calculator uses Go `float64` and JavaScript numbers, so results have ordinary floating-point precision. Very small nonzero operands can round to zero. The calculator uses the convention `0⁰ = 1` and returns real numbers without a fixed rounding rule.

## Run locally

Use Go 1.26 or later and Node.js 24. Run the following commands in separate terminals from the repository root.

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

Open the Vite URL shown in the terminal. The public API listens on port `8080` by default. The calculator listens on `127.0.0.1:8081` by default.

Set `API_ADDR` or `CALCULATOR_ADDR` to change a service's listen address. Set `CALCULATOR_SERVICE_URL` to the calculator's base URL if you move it. Vite proxies `/api` to `http://127.0.0.1:8080` by default. Set `VITE_API_TARGET` to use a different public API address in development. To serve the production build, serve `frontend/dist` and route `/api` to the public Go API on the same origin.

## Run with Docker

Use Docker with the Compose plugin. From the repository root, run:

```sh
docker compose up --build --detach --wait
```

Open `http://localhost:3000`. Nginx serves the production React build and forwards `/api` to the API container. The API and calculator communicate over the Compose network. The web port is the only published port. Set `WEB_PORT` if `3000` is in use.

The same API is available at `http://localhost:3000/api/calculate`. Run `docker compose down` to stop the stack.

## Deploy on Vercel

From the repository root, run `npx vercel@latest deploy`. The root `vercel.json` deploys the Vite frontend and two Go containers as Vercel Services. The `/api` rewrite sends browser requests to the public API, and Vercel supplies `CALCULATOR_SERVICE_URL` through a private service binding. [Vercel Services](https://vercel.com/docs/services) · [Service bindings](https://vercel.com/docs/services/bindings)

To check a deployment you can access, set `SMOKE_BASE_URL` to its URL when running `bash scripts/smoke-backend.sh`. For an authenticated preview, use `vercel curl` to call the deployed endpoint. [Vercel CLI curl](https://vercel.com/docs/cli/curl)

## Verification and coverage

| Area | Cases |
| --- | --- |
| Go calculation | All seven operations, zero and negative operands, decimals, division by zero, invalid real-number domains, unsupported operations, and overflow |
| Go HTTP | A successful calculation, valid zero vs. missing or null, wrong JSON types, malformed requests, and status codes and bodies for API errors |
| Service communication | The API forwards operands and operation, returns calculation errors, and handles an unavailable or slow calculator service |
| React form | Valid input submits the right operands and operation, zero is accepted, blank or invalid input blocks submission, the pending state prevents repeat submission, and success or API errors are displayed |
| React API client | Request shape and method, successful JSON, a structured API error, and a network failure |
| Manual check | Run both Go services and the frontend, calculate with the browser and `curl`, then check keyboard use and a narrow viewport |

```sh
# From backend/
go test ./... -coverpkg=./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

```sh
# From frontend/
npm run test -- --coverage
npm run build
```

Run `bash scripts/smoke-backend.sh` from the repository root to build and start both services and check arithmetic and error responses through the public API. It uses `curl` and `jq`. Set `SMOKE_API_PORT` or `SMOKE_CALCULATOR_PORT` if ports `18080` or `18081` are in use. To check an already running container stack, use `SMOKE_BASE_URL=http://localhost:3000 bash scripts/smoke-backend.sh`.

Local verification used Go 1.27.5 and Node.js 26.15.1. The Go tests covered 88.6% of backend statements, including the two command packages in the total. The frontend tests covered 100% of calculator feature lines and 97.56% of branches.

[GitHub Actions](.github/workflows/ci.yml) runs on pull requests and pushes to `main`. It checks Go formatting, tests both layers, builds the frontend, and verifies the Docker stack through its published web port. Download the `go-coverage` and `frontend-coverage` artifacts from a successful run for the full reports.

## Codex and Claude Code

Start `codex` or `claude` from the repository root. Both use the project instructions in [AGENTS.md](AGENTS.md), which Claude Code imports through [CLAUDE.md](CLAUDE.md). [Codex project instructions](https://learn.chatgpt.com/docs/agent-configuration/agents-md) · [Claude Code project instructions](https://code.claude.com/docs/en/memory)

Use `$worktree-task <description>` in Codex or `/worktree-task <description>` in Claude Code to carry a task through implementation, verification, commit, and the chosen landing path. The [shared workflow](.claude/skills/worktree-task/SKILL.md) keeps task changes in `.worktrees/` and cleans up after landing. Worktrees require an initial commit on `main`. Pull requests also require a remote and authenticated GitHub access.

The [AI prompt log](PROMPTS.md) records the prompts used to design and implement the calculator.
