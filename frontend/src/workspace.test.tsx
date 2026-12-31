import { StrictMode } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useResource } from "./api";
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
} from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { OrganizationSwitcher } from "./workspace";
import { UserMenu } from "./ui";
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
it("requests a switch by ID even if two organizations have the same name", () => {
  const change = vi.fn();
  const org = {
    id: 2,
    name: "Север",
    role: "owner",
    logo: "",
    description: "",
  };
  render(
    <MemoryRouter>
      <OrganizationSwitcher
        session={{
          org: 2,
          csrf: "",
          user: { id: 5, role: "owner", name: "Иван Петров", login: "demo" },
          organizations: [org, { ...org, id: 5, role: "employee" }],
        }}
        onSwitch={change}
      />
    </MemoryRouter>,
  );
  fireEvent.change(screen.getByRole("combobox", { name: "Организация" }), {
    target: { value: "5" },
  });
  expect(change).toHaveBeenCalledWith(5);
});
it("offers an accessible logout action", () => {
  const logout = vi.fn();
  render(<UserMenu name="Иван Петров" role="Владелец" logout={logout} />);
  fireEvent.click(screen.getByRole("button", { name: "Выйти" }));
  expect(logout).toHaveBeenCalledOnce();
});

it("aborts pending workspace requests on navigation and unmount", () => {
  const signals: AbortSignal[] = [];
  vi.stubGlobal(
    "fetch",
    (_url: string, { signal }: { signal: AbortSignal }) => {
      signals.push(signal);
      return new Promise<Response>((_, reject) => {
        signal.addEventListener("abort", () => reject(signal.reason), {
          once: true,
        });
      });
    },
  );
  const client = new QueryClient();
  const { rerender, unmount } = renderHook(
    (path: string) => useResource(path),
    {
      initialProps: "/directory",
      wrapper: ({ children }) => (
        <StrictMode>
          <QueryClientProvider client={client}>{children}</QueryClientProvider>
        </StrictMode>
      ),
    },
  );
  const first = signals.at(-1);
  expect(first?.aborted).toBe(false);
  rerender("/events");
  expect(first?.aborted).toBe(true);
  expect(signals.at(-1)?.aborted).toBe(false);
  unmount();
  expect(signals.every((signal) => signal.aborted)).toBe(true);
  client.clear();
});
