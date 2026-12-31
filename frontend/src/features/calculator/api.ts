export const operations = [
  { value: "add", label: "+ Add" },
  { value: "subtract", label: "− Subtract" },
  { value: "multiply", label: "× Multiply" },
  { value: "divide", label: "÷ Divide" },
] as const;

export type Operation = (typeof operations)[number]["value"];

type Calculation = {
  operation: Operation;
  a: number;
  b: number;
};

type CalculationResult =
  | { ok: true; result: number }
  | { ok: false; message: string };

const fallbackMessage = "Unable to calculate. Try again.";
const errorMessages = new Map([
  ["division_by_zero", "Cannot divide by zero."],
  ["non_finite_result", "The result is outside the supported range."],
  ["unsupported_operation", "Choose a supported operation."],
  ["calculator_timeout", "The calculation timed out. Try again."],
]);

export async function calculate(input: Calculation): Promise<CalculationResult> {
  try {
    const response = await fetch("/api/calculate", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    });
    const body: unknown = await response.json();

    if (typeof body === "object" && body !== null) {
      if (
        response.ok &&
        "result" in body &&
        typeof body.result === "number" &&
        Number.isFinite(body.result)
      ) {
        return { ok: true, result: body.result };
      }

      if (!response.ok && "error" in body) {
        const error = body.error;
        if (
          typeof error === "object" &&
          error !== null &&
          "code" in error &&
          typeof error.code === "string"
        ) {
          return {
            ok: false,
            message: errorMessages.get(error.code) ?? fallbackMessage,
          };
        }
      }
    }
  } catch {
    return { ok: false, message: fallbackMessage };
  }

  return { ok: false, message: fallbackMessage };
}
