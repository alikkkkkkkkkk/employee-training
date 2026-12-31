import { useState } from "react";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import {
  CourseEditor,
  QuestionEditor,
  newDraft,
  newQuestion,
} from "./studio-editor";
import { Markdown } from "./studio-markdown";
import { EmployeePicker } from "./studio-assignments";

afterEach(cleanup);
it("renders only supported formatting and safe web links", () => {
  const view = render(
    <Markdown
      text={
        "# Заголовок\n- **важно**\n! Подсказка\n[сайт](https://example.org)\n[опасно](javascript:alert())\n<img src=x onerror=alert()>"
      }
    />,
  );
  expect(screen.getAllByRole("link")).toHaveLength(1);
  expect(screen.getByRole("link").getAttribute("rel")).toContain("noreferrer");
  expect(view.container.querySelector("img")).toBeNull();
  expect(
    screen.getByRole("listitem").querySelector("strong")?.textContent,
  ).toBe("важно");
});
it("moves a lesson to a different module with its text", () => {
  function Demo() {
    const [value, set] = useState(newDraft);
    return <CourseEditor value={value} onChange={set} documents={[]} />;
  }
  render(<Demo />);
  for (const name of ["Введение", "Практика"]) {
    fireEvent.click(screen.getByText("Добавить модуль"));
    fireEvent.change(screen.getByLabelText("Название модуля"), {
      target: { value: name },
    });
  }
  fireEvent.click(screen.getByText("Добавить урок"));
  fireEvent.change(screen.getByLabelText("Текст урока"), {
    target: { value: "Цель" },
  });
  fireEvent.change(screen.getByLabelText(/Модуль урока/), {
    target: { value: "0" },
  });
  expect(screen.getByText("Урок 1.1")).toBeTruthy();
  expect(screen.getByDisplayValue("Цель")).toBeTruthy();
});
it("renumbers correct answers when an option is deleted", () => {
  function Demo() {
    const [value, set] = useState(newQuestion);
    return <QuestionEditor value={value} onChange={set} />;
  }
  render(<Demo />);
  fireEvent.click(screen.getByText(/Добавить вариант/));
  fireEvent.click(screen.getByLabelText("Верный вариант 3"));
  fireEvent.click(screen.getByLabelText("Удалить вариант 1"));
  expect(
    (screen.getByLabelText("Верный вариант 2") as HTMLInputElement).checked,
  ).toBe(true);
});
it("filters inactive accounts and managers from the assignment picker", () => {
  const members = ["employee", "mentor", "employee"].map((role, i) => ({
    role,
    id: i + 1,
    active: i !== 2,
    name: "Имя",
    email: "a@example.org",
    department: 0,
    mentor: 0,
  }));
  render(<EmployeePicker members={members} value={[]} onChange={() => {}} />);
  expect(screen.getAllByRole("checkbox")).toHaveLength(1);
});
