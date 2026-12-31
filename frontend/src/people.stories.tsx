import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button, Toast } from "./ui";
import {
  ConfirmationDialog,
  DataTable,
  DepartmentSelector,
  FormField,
  Pagination,
  RoleSelector,
  SearchInput,
  StatusBadge,
} from "./peopleControls";

const meta = {
  title: "Поток/Управление командой",
  decorators: [
    (Story) => (
      <div className="grid gap-5 max-w-3xl">
        <Story />
      </div>
    ),
  ],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

const departments = [
  { id: 1, name: "Склад", description: "", lead: 0, archived: false },
  { id: 2, name: "Закупки", description: "", lead: 0, archived: true },
];
const people = [
  { id: 1, name: "Яна Васильева", active: true },
  { id: 2, name: "Игорь Сидоров", active: false },
  { id: 3, name: "Анна Воскресенская", active: true },
];

export const Staff: Story = {
  name: "Поиск, таблица с пагинацией и статусы",
  render: function Staff() {
    const [query, set] = useState("");
    const rows = people.filter((p) =>
      p.name.toLowerCase().includes(query.trim().toLowerCase()),
    );
    return (
      <section className="people-panel">
        <div className="p-5">
          <SearchInput value={query} onChange={(e) => set(e.target.value)} />
        </div>
        <DataTable
          key={query}
          pageSize={2}
          rows={rows}
          caption="Команда"
          columns={["Имя", "Статус"]}
          cells={(p) => [p.name, <StatusBadge active={p.active} />]}
          empty="Сотрудники не найдены"
        />
      </section>
    );
  },
};

export const Assignment: Story = {
  name: "Роль, отдел и описание",
  render: () => (
    <>
      <RoleSelector allowAdmin defaultValue="employee" />
      <DepartmentSelector departments={departments} />
      <FormField label="Описание" placeholder="Чем занимается отдел" />
    </>
  ),
};

export const Filter: Story = {
  name: "Фильтры и недоступные поля",
  render: () => (
    <>
      <RoleSelector filter />
      <DepartmentSelector filter departments={departments} />
      <RoleSelector disabled defaultValue="mentor" />
      <FormField disabled label="Описание" value="Отдел в архиве" />
    </>
  ),
};

export const Pages: Story = {
  name: "Навигация по страницам",
  render: function Pages() {
    const [page, set] = useState(1);
    return <Pagination page={page} total={4} onChange={set} />;
  },
};

export const Confirm: Story = {
  name: "Подтверждение деактивации",
  render: function Confirm() {
    const [open, setOpen] = useState(false);
    const [success, setSuccess] = useState(false);
    return (
      <>
        <Button variant="danger" onClick={() => setOpen(true)}>
          Деактивировать
        </Button>
        {open && (
          <ConfirmationDialog
            title="Закрыть доступ?"
            confirm="Деактивировать"
            onClose={() => setOpen(false)}
            onConfirm={() => {
              setOpen(false);
              setSuccess(true);
            }}
          >
            Сотрудник потеряет доступ к организации. Результаты обучения
            сохранятся.
          </ConfirmationDialog>
        )}
        {success && (
          <Toast message="Доступ закрыт" onClose={() => setSuccess(false)} />
        )}
      </>
    );
  },
};
