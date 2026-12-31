import { useRef, useState, type FormEvent } from "react";
import { calculate, operations, type Operation } from "./api";
import "./calculator.css";

type RequestState =
  | { status: "idle" }
  | { status: "pending" }
  | { status: "success"; result: number | string }
  | { status: "error"; message: string; field?: "first" | "second" };

const decimal = /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:e[+-]?\d+)?$/i;

const operandLabels: Partial<Record<Operation, { first: string; second?: string }>> = {
  power: { first: "Base", second: "Exponent" },
  sqrt: { first: "Number" },
  percentage: { first: "Percent", second: "Amount" },
};

function parseOperand(input: string): number {
  const trimmed = input.trim();
  return decimal.test(trimmed) ? Number(trimmed) : Number.NaN;
}

export function Calculator() {
  const [first, setFirst] = useState("");
  const [second, setSecond] = useState("");
  const [operation, setOperation] = useState<Operation>("add");
  const [request, setRequest] = useState<RequestState>({ status: "idle" });
  const firstInput = useRef<HTMLInputElement>(null);
  const secondInput = useRef<HTMLInputElement>(null);

  const pending = request.status === "pending";
  const invalidField = request.status === "error" ? request.field : undefined;
  const unary = operation === "sqrt";
  const firstLabel = operandLabels[operation]?.first ?? "First number";
  const secondLabel = operandLabels[operation]?.second ?? "Second number";

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (pending) {
      return;
    }

    const a = parseOperand(first);
    const b = unary ? 0 : parseOperand(second);
    const invalid = !Number.isFinite(a)
      ? "first"
      : !Number.isFinite(b)
        ? "second"
        : undefined;

    if (invalid) {
      const label = invalid === "first" ? firstLabel : secondLabel;
      setRequest({
        status: "error",
        field: invalid,
        message: `Enter a valid ${label.toLowerCase()}.`,
      });
      const input = invalid === "first" ? firstInput : secondInput;
      input.current?.focus();
      return;
    }

    setRequest({ status: "pending" });
    const outcome = await calculate(unary ? { operation, a } : { operation, a, b });
    setRequest(
      outcome.ok
        ? { status: "success", result: outcome.result }
        : { status: "error", message: outcome.message },
    );
  }

  return (
    <section className="calculator" aria-labelledby="calculator-heading">
      <header className="calculator-header">
        <span className="calculator-mark" aria-hidden="true">=</span>
        <h1 id="calculator-heading">Calculator</h1>
      </header>

      <form onSubmit={submit} aria-labelledby="calculator-heading">
        <div className="calculator-fields" data-arity={unary ? "one" : "two"}>
          <div className="calculator-field">
            <label htmlFor="first-number">{firstLabel}</label>
            <input
              id="first-number"
              ref={firstInput}
              inputMode="decimal"
              autoComplete="off"
              value={first}
              readOnly={pending}
              aria-invalid={invalidField === "first"}
              aria-describedby={invalidField === "first" ? "calculation-feedback" : undefined}
              onChange={(event) => setFirst(event.target.value)}
            />
          </div>

          <div className="calculator-field">
            <label htmlFor="operation">Operation</label>
            <select
              id="operation"
              value={operation}
              disabled={pending}
              aria-describedby={operation === "percentage" ? "percentage-help" : undefined}
              onChange={(event) => {
                const option = operations.find(({ value }) => value === event.target.value);
                if (option) {
                  setOperation(option.value);
                  setRequest({ status: "idle" });
                }
              }}
            >
              {operations.map(({ value, label }) => (
                <option key={value} value={value}>{label}</option>
              ))}
            </select>
          </div>

          {!unary && (
            <div className="calculator-field">
              <label htmlFor="second-number">{secondLabel}</label>
              <input
                id="second-number"
                ref={secondInput}
                inputMode="decimal"
                autoComplete="off"
                value={second}
                readOnly={pending}
                aria-invalid={invalidField === "second"}
                aria-describedby={invalidField === "second" ? "calculation-feedback" : undefined}
                onChange={(event) => setSecond(event.target.value)}
              />
            </div>
          )}
        </div>
        {operation === "percentage" && (
          <p className="calculator-help" id="percentage-help">Find a percent of the amount.</p>
        )}

        <button className="calculator-submit" type="submit" disabled={pending}>
          {pending ? "Calculating…" : "Calculate"}
        </button>
      </form>

      <div className="calculator-result" data-status={request.status} role="status" aria-atomic="true">
        <span className="calculator-result-label">Result</span>{" "}
        <span id="calculation-feedback" className="calculator-result-value">
          {request.status === "idle" && <span aria-hidden="true">—</span>}
          {request.status === "pending" && "Calculating…"}
          {request.status === "success" && request.result.toString()}
          {request.status === "error" && request.message}
        </span>
      </div>
    </section>
  );
}
