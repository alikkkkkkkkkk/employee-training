import { StrictMode } from "react";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ErrorBoundary } from "./ErrorBoundary";

afterEach(cleanup);

it("offers a reload instead of a blank screen when rendering fails", () => {
  function BrokenPage(): never {
    throw new Error("internal details");
  }
  const onCaughtError = vi.fn();
  render(
    <StrictMode>
      <ErrorBoundary>
        <BrokenPage />
      </ErrorBoundary>
    </StrictMode>,
    { onCaughtError },
  );
  expect(onCaughtError).toHaveBeenCalled();
  expect(screen.getByRole("alert").textContent).not.toContain(
    "internal details",
  );
  expect(
    screen.getByRole("button", { name: "Перезагрузить страницу" }),
  ).toBeTruthy();
});
