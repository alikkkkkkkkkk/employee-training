import { useState, type ComponentProps, type ReactNode } from "react";
import { ChevronLeft, ChevronRight, Search } from "lucide-react";
import type { Department } from "./company";
import { Alert, Badge, Button, EmptyState, Modal, Select, Table } from "./ui";
import "./people.css";

export const roleNames: Record<string, string> = {
  owner: "Владелец",
  admin: "Администратор",
  mentor: "Наставник",
  employee: "Сотрудник",
};

export function RoleSelector({
  allowAdmin,
  filter = false,
  ...props
}: ComponentProps<"select"> & { allowAdmin?: boolean; filter?: boolean }) {
  return (
    <Select label="Роль" {...props}>
      {filter && <option value="">Все роли</option>}
      {filter && <option value="owner">Владелец</option>}
      {(filter || allowAdmin) && <option value="admin">Администратор</option>}
      <option value="mentor">Наставник</option>
      <option value="employee">Сотрудник</option>
    </Select>
  );
}

export function DepartmentSelector({
  departments,
  filter = false,
  ...props
}: ComponentProps<"select"> & { departments: Department[]; filter?: boolean }) {
  return (
    <Select label="Отдел" {...props}>
      {filter && <option value="">Все отделы</option>}
      {!filter && props.required && (
        <option value="" disabled>
          Выберите отдел
        </option>
      )}
      <option value={0}>Без отдела</option>
      {departments
        .filter((d) => filter || !d.archived)
        .map((d) => (
          <option key={d.id} value={d.id}>
            {d.name}
            {d.archived ? " (архив)" : ""}
          </option>
        ))}
    </Select>
  );
}

export function FormField({
  label,
  ...props
}: ComponentProps<"textarea"> & { label: string }) {
  return (
    <label className="field">
      {label}
      <textarea className="control" rows={3} {...props} />
    </label>
  );
}

export function SearchInput(props: ComponentProps<"input">) {
  return (
    <label className="field">
      Поиск
      <span className="people-search">
        <Search size={17} aria-hidden />
        <input
          type="search"
          className="control"
          placeholder="Имя или почта"
          {...props}
        />
      </span>
    </label>
  );
}

export function StatusBadge({ active }: { active: boolean }) {
  return active ? (
    <Badge tone="success">Активен</Badge>
  ) : (
    <Badge>Без доступа</Badge>
  );
}

export function ConfirmationDialog({
  title,
  children,
  confirm,
  onConfirm,
  onClose,
  loading,
  error,
}: {
  title: string;
  children: ReactNode;
  confirm: string;
  onConfirm: () => void;
  onClose: () => void;
  loading?: boolean;
  error?: Error | null;
}) {
  return (
    <Modal
      title={title}
      onClose={() => {
        if (!loading) onClose();
      }}
    >
      <div className="grid gap-5">
        <div className="text-muted">{children}</div>
        {error && <Alert>{error.message}</Alert>}
        <div className="flex flex-wrap gap-2 justify-end">
          <Button variant="secondary" disabled={loading} onClick={onClose}>
            Отмена
          </Button>
          <Button variant="danger" loading={loading} onClick={onConfirm}>
            {confirm}
          </Button>
        </div>
      </div>
    </Modal>
  );
}

export function Pagination({
  page,
  total,
  onChange,
}: {
  page: number;
  total: number;
  onChange: (page: number) => void;
}) {
  return (
    <nav aria-label="Страницы" className="flex items-center gap-2">
      <Button
        variant="quiet"
        aria-label="Предыдущая страница"
        disabled={page === 1}
        onClick={() => onChange(page - 1)}
      >
        <ChevronLeft size={18} />
      </Button>
      <span aria-live="polite">
        {page} из {total}
      </span>
      <Button
        variant="quiet"
        aria-label="Следующая страница"
        disabled={page === total}
        onClick={() => onChange(page + 1)}
      >
        <ChevronRight size={18} />
      </Button>
    </nav>
  );
}

export function DataTable<T extends { id: number }>({
  rows,
  columns,
  caption,
  cells,
  empty,
  children,
  pageSize = 10,
}: {
  rows: T[];
  columns: string[];
  caption: string;
  cells: (row: T) => ReactNode[];
  empty: string;
  children?: ReactNode;
  pageSize?: number;
}) {
  const [selectedPage, setPage] = useState(1);
  const pages = Math.ceil(rows.length / pageSize);
  const page = Math.min(selectedPage, pages);
  if (!rows.length) return <EmptyState title={empty}>{children}</EmptyState>;
  return (
    <div className="people-table">
      <Table columns={columns} caption={caption}>
        {rows.slice((page - 1) * pageSize, page * pageSize).map((row) => (
          <tr key={row.id}>
            {cells(row).map((cell, index) => (
              <td key={columns[index]} data-label={columns[index]}>
                {cell}
              </td>
            ))}
          </tr>
        ))}
      </Table>
      {pages > 1 && (
        <div className="spread people-pagination">
          <span>
            Записи {(page - 1) * pageSize + 1}–
            {Math.min(page * pageSize, rows.length)} из {rows.length}
          </span>
          <Pagination page={page} total={pages} onChange={setPage} />
        </div>
      )}
    </div>
  );
}
