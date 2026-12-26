import { afterEach, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { Button, Input, QuizQuestion, ProgressBar, Tabs } from "./ui";

afterEach(cleanup);

it("prevents a second submit while loading", () => {
  const send = vi.fn();
  render(
    <Button loading onClick={send}>
      Отправить
    </Button>,
  );
  fireEvent.click(screen.getByRole("button"));
  expect(send).not.toHaveBeenCalled();
});

it("associates the validation message with an input", () => {
  render(<Input label="Логин" error="Укажите логин" />);
  const input = screen.getByRole("textbox");
  expect(input.getAttribute("aria-invalid")).toBe("true");
  expect(input.getAttribute("aria-describedby")).toBe(
    screen.getByText("Укажите логин").id,
  );
});

it("keeps question choices independent and submits zero-based indexes", () => {
  const select = vi.fn();
  render(
    <>
      {[1, 2].map((n) => (
        <QuizQuestion
          key={n}
          number={n}
          label="Вопрос"
          options={["Да", "Нет"]}
          onChange={select}
          value={0}
        />
      ))}
    </>,
  );
  expect(screen.getAllByRole("radio", { checked: true })).toHaveLength(2);
  fireEvent.click(screen.getAllByLabelText("Нет")[1]);
  expect(select).toHaveBeenCalledWith(1);
});

it("reports rounded progress to assistive technology", () => {
  render(<ProgressBar value={100 / 3} />);
  expect(screen.getByRole("progressbar").getAttribute("aria-valuenow")).toBe(
    "33",
  );
});

it("exposes and changes the active course filter", () => {
  const change = vi.fn();
  render(
    <Tabs
      label="Курсы"
      selected="all"
      items={[
        { id: "all", label: "Все" },
        { id: "done", label: "Завершены" },
      ]}
      onChange={change}
    />,
  );
  expect(screen.getByRole("button", { pressed: true }).textContent).toBe("Все");
  fireEvent.click(screen.getByText("Завершены"));
  expect(change).toHaveBeenCalledWith("done");
});
