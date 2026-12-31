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
