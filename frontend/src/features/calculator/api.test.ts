import { afterEach, describe, expect, it, vi } from "vitest";
import { calculate } from "./api";

const input = { operation: "divide", a: 7, b: 2 } as const;

afterEach(() => vi.unstubAllGlobals());

describe("calculate", () => {
  it("posts the operands and returns a numeric result", async () => {
    const fetch = vi.fn().mockResolvedValue(Response.json({ result: 3.5 }));
    vi.stubGlobal("fetch", fetch);

    await expect(calculate(input)).resolves.toEqual({ ok: true, result: 3.5 });
    expect(fetch).toHaveBeenCalledWith("/api/calculate", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: '{"operation":"divide","a":7,"b":2}',
    });
  });

  it("uses the error code to explain division by zero", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json(
      { error: { code: "division_by_zero", message: "API detail" } },
      { status: 422 },
    )));

    await expect(calculate({ ...input, b: 0 })).resolves.toEqual({
      ok: false,
      message: "Cannot divide by zero.",
    });
  });

  it.each([
    [{ operation: "sqrt", a: -1 }, "Enter a nonnegative number for square root."],
    [
      { operation: "power", a: -2, b: 0.5 },
      "Use an integer exponent for a negative base, or a nonnegative exponent for zero.",
    ],
  ] as const)("explains undefined operands for %j", async (calculation, message) => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json(
      { error: { code: "invalid_operation_domain" } },
      { status: 422 },
    )));

    await expect(calculate(calculation)).resolves.toEqual({ ok: false, message });
  });

  it("shows a fallback when the service sends an unknown error code", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json(
      { error: { code: "unrecognized_code" } },
      { status: 500 },
    )));

    await expect(calculate(input)).resolves.toEqual({
      ok: false,
      message: "Unable to calculate. Try again.",
    });
  });

  it.each([
    ["a string result", () => Response.json({ result: "3.5" })],
    ["a non-finite result", () => new Response('{"result":1e309}')],
    ["a null result payload", () => Response.json(null)],
    ["a malformed body", () => new Response("<p>Service unavailable</p>")],
  ])("shows a fallback for %s", async (_name, response) => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response()));

    await expect(calculate(input)).resolves.toEqual({
      ok: false,
      message: "Unable to calculate. Try again.",
    });
  });

  it("shows a fallback after a network failure", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));

    await expect(calculate(input)).resolves.toEqual({
      ok: false,
      message: "Unable to calculate. Try again.",
    });
  });
});
