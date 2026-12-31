import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Calculator } from "./Calculator";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Calculator", () => {
  it("submits typed operands and the selected operation with Enter", async () => {
    const user = userEvent.setup();
    const fetch = vi.fn().mockResolvedValue(Response.json({ result: 0 }));
    vi.stubGlobal("fetch", fetch);
    render(<Calculator />);

    await user.type(screen.getByRole("textbox", { name: "First number" }), " 0 ");
    await user.selectOptions(screen.getByRole("combobox", { name: "Operation" }), "multiply");
    await user.type(screen.getByRole("textbox", { name: "Second number" }), " -1.5e+2 {Enter}");

    expect(fetch).toHaveBeenCalledWith("/api/calculate", expect.objectContaining({
      body: '{"operation":"multiply","a":0,"b":-150}',
    }));
    expect(await screen.findByText("0")).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("Result 0");
  });

  it("submits square root with one operand and restores the second draft for binary operations", async () => {
    const user = userEvent.setup();
    const fetch = vi.fn().mockResolvedValue(Response.json({ result: 9 }));
    vi.stubGlobal("fetch", fetch);
    render(<Calculator />);

    const operation = screen.getByRole("combobox", { name: "Operation" });
    await user.type(screen.getByRole("textbox", { name: "Second number" }), "invalid");
    await user.selectOptions(operation, "sqrt");

    expect(screen.getAllByRole("textbox")).toHaveLength(1);
    await user.type(screen.getByRole("textbox", { name: "Number" }), "81{Enter}");
    expect(fetch).toHaveBeenCalledWith("/api/calculate", expect.objectContaining({
      body: '{"operation":"sqrt","a":81}',
    }));
    expect(await screen.findByText("9")).toBeInTheDocument();

    await user.selectOptions(operation, "power");
    expect(screen.getByRole("textbox", { name: "Base" })).toHaveValue("81");
    expect(screen.getByRole("textbox", { name: "Exponent" })).toHaveValue("invalid");
    expect(screen.getByRole("status")).not.toHaveTextContent("9");
  });

  it("identifies and submits the percent and amount", async () => {
    const user = userEvent.setup();
    const fetch = vi.fn().mockResolvedValue(Response.json({ result: 30 }));
    vi.stubGlobal("fetch", fetch);
    render(<Calculator />);

    const operation = screen.getByRole("combobox", { name: "Operation" });
    await user.selectOptions(operation, "percentage");
    expect(operation).toHaveAccessibleDescription("Find a percent of the amount.");
    await user.type(screen.getByRole("textbox", { name: "Percent" }), "15");
    await user.type(screen.getByRole("textbox", { name: "Amount" }), "200{Enter}");

    expect(fetch).toHaveBeenCalledWith("/api/calculate", expect.objectContaining({
      body: '{"operation":"percentage","a":15,"b":200}',
    }));
    expect(await screen.findByText("30")).toBeInTheDocument();
  });

  it("displays a large power in scientific notation without converting it to a number", async () => {
    const user = userEvent.setup();
    const fetch = vi.fn().mockResolvedValue(Response.json({ scientific_result: "1.41246703214e+1505" }));
    vi.stubGlobal("fetch", fetch);
    render(<Calculator />);

    await user.selectOptions(screen.getByRole("combobox", { name: "Operation" }), "power");
    await user.type(screen.getByRole("textbox", { name: "Base" }), "2");
    await user.type(screen.getByRole("textbox", { name: "Exponent" }), "5000{Enter}");

    expect(fetch).toHaveBeenCalledWith("/api/calculate", expect.objectContaining({
      body: '{"operation":"power","a":2,"b":5000}',
    }));
    expect(await screen.findByText("1.41246703214e+1505")).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("Result 1.41246703214e+1505");
  });

  it.each([
    [" ", "2", "First", "Enter a valid first number."],
    ["1", "0x10", "Second", "Enter a valid second number."],
    ["1", "1e309", "Second", "Enter a valid second number."],
  ])("blocks invalid operands %j and %j", async (first, second, field, message) => {
    const user = userEvent.setup();
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);
    render(<Calculator />);

    await user.type(screen.getByRole("textbox", { name: "First number" }), first);
    await user.type(screen.getByRole("textbox", { name: "Second number" }), second);
    await user.click(screen.getByRole("button", { name: "Calculate" }));

    const invalidInput = screen.getByRole("textbox", { name: `${field} number` });
    expect(invalidInput).toHaveFocus();
    expect(invalidInput).toBeInvalid();
    expect(screen.getByRole("status")).toHaveTextContent(message);
    expect(fetch).not.toHaveBeenCalled();
  });

  it("clears the previous result, blocks repeat submission, and announces the next error", async () => {
    const user = userEvent.setup();
    let completeRequest: (response: Response) => void = () => {};
    const pendingRequest = new Promise<Response>((resolve) => {
      completeRequest = resolve;
    });
    const fetch = vi.fn()
      .mockResolvedValueOnce(Response.json({ result: 7 }))
      .mockReturnValueOnce(pendingRequest);
    vi.stubGlobal("fetch", fetch);
    render(<Calculator />);

    await user.type(screen.getByRole("textbox", { name: "First number" }), "7");
    await user.type(screen.getByRole("textbox", { name: "Second number" }), "0");
    await user.click(screen.getByRole("button", { name: "Calculate" }));

    expect(await screen.findByText("7")).toBeInTheDocument();

    await user.selectOptions(screen.getByRole("combobox", { name: "Operation" }), "divide");
    await user.click(screen.getByRole("button", { name: "Calculate" }));

    expect(screen.getByRole("button", { name: "Calculating…" })).toBeDisabled();
    expect(screen.getByRole("status")).toHaveTextContent("Calculating…");
    expect(screen.queryByText("7")).not.toBeInTheDocument();
    fireEvent.submit(screen.getByRole("form", { name: "Calculator" }));
    expect(fetch).toHaveBeenCalledTimes(2);

    completeRequest(Response.json({ error: { code: "division_by_zero" } }, { status: 422 }));
    expect(await screen.findByText("Cannot divide by zero.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Calculate" })).toBeEnabled();
  });
});
