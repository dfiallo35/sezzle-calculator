export const operations = [
  { value: "add", label: "+ Add" },
  { value: "subtract", label: "− Subtract" },
  { value: "multiply", label: "× Multiply" },
  { value: "divide", label: "÷ Divide" },
  { value: "power", label: "^ Power" },
  { value: "sqrt", label: "√ Square root" },
  { value: "percentage", label: "% Percentage" },
] as const;

export type Operation = (typeof operations)[number]["value"];

type Calculation = {
  a: number;
} & (
  | { operation: "sqrt"; b?: never }
  | { operation: Exclude<Operation, "sqrt">; b: number }
);

type CalculationResult =
  | { ok: true; result: number | string }
  | { ok: false; message: string };

const fallbackMessage = "Unable to calculate. Try again.";
const scientificNotation = /^-?[1-9](\.[0-9]{1,11})?e[+-][1-9][0-9]*$/;
const errorMessages = new Map([
  ["division_by_zero", "Cannot divide by zero."],
  ["non_finite_result", "The result is outside the supported range."],
  ["unsupported_operation", "Choose a supported operation."],
  ["calculator_timeout", "The calculation timed out. Try again."],
]);

const domainErrorMessages: Partial<Record<Operation, string>> = {
  sqrt: "Enter a nonnegative number for square root.",
  power: "Use an integer exponent for a negative base, or a nonnegative exponent for zero.",
};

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

      if (
        response.ok &&
        input.operation === "power" &&
        !("result" in body) &&
        "scientific_result" in body &&
        typeof body.scientific_result === "string" &&
        scientificNotation.test(body.scientific_result)
      ) {
        return { ok: true, result: body.scientific_result };
      }

      if (!response.ok && "error" in body) {
        const error = body.error;
        if (
          typeof error === "object" &&
          error !== null &&
          "code" in error &&
          typeof error.code === "string"
        ) {
          const message = error.code === "invalid_operation_domain"
            ? domainErrorMessages[input.operation]
            : errorMessages.get(error.code);
          return { ok: false, message: message ?? fallbackMessage };
        }
      }
    }
  } catch {
    return { ok: false, message: fallbackMessage };
  }

  return { ok: false, message: fallbackMessage };
}
