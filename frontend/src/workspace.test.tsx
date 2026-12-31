import { afterEach, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { OrganizationSwitcher } from "./workspace";
import { UserMenu } from "./ui";
afterEach(cleanup);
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
