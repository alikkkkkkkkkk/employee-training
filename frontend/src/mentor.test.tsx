import { afterEach, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { QueryClientProvider } from "@tanstack/react-query";
import { client } from "./api";
import { Team } from "./mentor";

afterEach(() => {
  cleanup();
  client.clear();
  vi.unstubAllGlobals();
});

it("counts trained people separately from completed assignments and filters the team", async () => {
  const completed = {
    progress: { completed: true, remaining: 2, total: 3, passed: 3, best: 9 },
  };
  const active = {
    progress: {
      completed: false,
      remaining: 3,
      total: 3,
      passed: 1,
      best: null,
    },
  };
  const team = [
    {
      id: 1,
      name: "Иван Петров",
      login: "employee",
      courses: [completed, completed],
    },
    {
      id: 2,
      name: "Мария Волкова",
      login: "employee2",
      courses: [completed, active],
    },
  ];
  const stats = {
    employees: 2,
    assignments: 4,
    completed: 3,
    averageProgress: 83,
    averageScore: 9,
  };
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) =>
      Response.json(path.endsWith("/stats") ? stats : team),
    ),
  );
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <Team />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  await screen.findByText("Мария Волкова");
  expect(screen.getByText("Обучены").nextElementSibling?.textContent).toBe("1");
  expect(screen.getByText("Завершено · 3")).toBeDefined();
  fireEvent.change(screen.getByRole("combobox"), {
    target: { value: "active" },
  });
  expect(screen.queryByText("Иван Петров")).toBeNull();
  expect(screen.getByText("Мария Волкова")).toBeDefined();
  fireEvent.change(screen.getByRole("searchbox"), {
    target: { value: "Иван" },
  });
  expect(screen.getByText("Сотрудники не найдены")).toBeDefined();
});
