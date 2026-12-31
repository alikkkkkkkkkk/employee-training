import { useEffect, useId, useRef } from "react";
import type { ReactNode, ComponentProps, CSSProperties } from "react";
import {
  AlertCircle,
  Check,
  ChevronDown,
  CircleCheck,
  FolderOpen,
  Layers,
  LoaderCircle,
  LogOut,
  X,
} from "lucide-react";
import { Link, NavLink } from "react-router-dom";

export function Button({
  variant = "primary",
  loading = false,
  children,
  disabled,
  className = "",
  type = "button",
  ...props
}: ComponentProps<"button"> & {
  variant?: "primary" | "secondary" | "quiet" | "danger";
  loading?: boolean;
}) {
  return (
    <button
      type={type}
      className={["button", variant, className].join(" ")}
      disabled={disabled || loading}
      aria-busy={loading}
      {...props}
    >
      {loading && (
        <LoaderCircle aria-hidden size={17} className="animate-spin" />
      )}
      {children}
    </button>
  );
}

export function Input({
  label,
  error,
  ...props
}: ComponentProps<"input"> & { label: string; error?: string }) {
  const id = useId();
  return (
    <label className="field">
      {label}
      <input
        className="control"
        aria-invalid={Boolean(error)}
        aria-describedby={error ? id : undefined}
        {...props}
      />
      {error && (
        <span className="error-text" id={id}>
          {error}
        </span>
      )}
    </label>
  );
}

export function Select({
  label,
  children,
  ...props
}: ComponentProps<"select"> & { label: string }) {
  return (
    <label className="field">
      {label}
      <span className="select-wrap">
        <select className="control" {...props}>
          {children}
        </select>
        <ChevronDown aria-hidden size={16} />
      </span>
    </label>
  );
}

export function Checkbox({
  label,
  ...props
}: Omit<ComponentProps<"input">, "type"> & { label: string }) {
  return (
    <label className="checkbox">
      <input type="checkbox" {...props} />
      {label}
    </label>
  );
}

export type RadioProps = {
  label: string;
  options: string[];
  value?: number;
  onChange: (value: number) => void;
  disabled?: boolean;
};
export function RadioGroup({
  label,
  options,
  value,
  onChange,
  disabled,
}: RadioProps) {
  const name = useId();
  return (
    <fieldset disabled={disabled} className="radio-group">
      <legend>{label}</legend>
      {options.map((option, i) => (
        <label key={i} className={value === i ? "chosen" : ""}>
          <input
            type="radio"
            name={name}
            checked={value === i}
            onChange={() => onChange(i)}
          />
          {option}
        </label>
      ))}
    </fieldset>
  );
}

export function Badge({
  tone = "neutral",
  children,
}: {
  tone?: "neutral" | "success" | "accent" | "warning" | "danger";
  children: ReactNode;
}) {
  return <span className={"badge " + tone}>{children}</span>;
}

export function Avatar({ name }: { name: string }) {
  const initials = name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part.charAt(0))
    .join("");
  return (
    <span className="avatar" aria-hidden>
      {initials}
    </span>
  );
}

export function ProgressBar({
  value,
  label = "Прогресс",
  caption = true,
}: {
  value: number;
  label?: string;
  caption?: boolean;
}) {
  const percent = Math.max(0, Math.min(100, Math.round(value)));
  return (
    <div className="progress">
      <div
        role="progressbar"
        aria-label={label}
        aria-valuenow={percent}
        aria-valuemin={0}
        aria-valuemax={100}
      >
        <div style={{ width: percent + "%" }} />
      </div>
      {caption && <span>{percent}%</span>}
    </div>
  );
}

export function Modal({
  title,
  onClose,
  children,
}: {
  title: string;
  onClose: () => void;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const id = useId();
  useEffect(() => {
    const dialog = ref.current!;
    dialog.showModal();
    return () => dialog.close();
  }, []);
  return (
    <dialog
      ref={ref}
      aria-labelledby={id}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <div className="spread">
        <h2 id={id}>{title}</h2>
        <Button variant="quiet" aria-label="Закрыть" onClick={onClose}>
          <X size={18} />
        </Button>
      </div>
      {children}
    </dialog>
  );
}

export function Table({
  columns,
  children,
  caption,
}: {
  columns: string[];
  children: ReactNode;
  caption: string;
}) {
  return (
    <div
      className="table-scroll"
      tabIndex={0}
      role="region"
      aria-label={caption}
    >
      <table>
        <caption className="sr-only">{caption}</caption>
        <thead>
          <tr>
            {columns.map((col) => (
              <th key={col} scope="col">
                {col}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  );
}

export function Tabs<T extends string>({
  label,
  items,
  selected,
  onChange,
}: {
  label: string;
  items: ReadonlyArray<{ id: T; label: string }>;
  selected: T;
  onChange: (id: T) => void;
}) {
  return (
    <div className="tabs" role="group" aria-label={label}>
      {items.map((item) => (
        <button
          type="button"
          key={item.id}
          aria-pressed={selected === item.id}
          onClick={() => onChange(item.id)}
        >
          {item.label}
        </button>
      ))}
    </div>
  );
}

export function Alert({
  children,
  tone = "danger",
}: {
  children: ReactNode;
  tone?: "success" | "danger" | "accent";
}) {
  const Icon = tone === "success" ? CircleCheck : AlertCircle;
  return (
    <div
      className={"alert " + tone}
      role={tone === "danger" ? "alert" : "status"}
    >
      <Icon size={20} aria-hidden />
      <div>{children}</div>
    </div>
  );
}

export function Toast({
  message,
  onClose,
}: {
  message: string;
  onClose: () => void;
}) {
  useEffect(() => {
    const timer = setTimeout(onClose, 4500);
    return () => clearTimeout(timer);
  }, [onClose]);
  return (
    <div role="status" className="toast">
      <Check size={18} />
      {message}
      <button type="button" aria-label="Закрыть уведомление" onClick={onClose}>
        <X size={17} />
      </button>
    </div>
  );
}

export function Skeleton() {
  return (
    <div role="status" className="skeleton">
      <span className="sr-only">Загрузка…</span>
      <div />
      <div />
      <div />
    </div>
  );
}

export function EmptyState({
  title,
  children,
}: {
  title: string;
  children?: ReactNode;
}) {
  return (
    <div className="empty">
      <FolderOpen aria-hidden size={36} />
      <h3>{title}</h3>
      {children}
    </div>
  );
}

export function ErrorState({
  error,
  retry,
}: {
  error: Error;
  retry?: () => void;
}) {
  return (
    <div className="empty">
      <AlertCircle aria-hidden size={36} />
      <h3>Не удалось загрузить данные</h3>
      <p>{error.message}</p>
      {retry && (
        <Button variant="secondary" onClick={retry}>
          Повторить
        </Button>
      )}
    </div>
  );
}

export function Brand() {
  return (
    <span className="brand">
      <span>
        <Layers size={23} strokeWidth={2.25} />
      </span>
      Поток
    </span>
  );
}

export function Sidebar({
  switcher,
  name,
  role,
  items,
  logout,
}: {
  name: string;
  role: string;
  switcher?: ReactNode;
  items: { to: string; label: string; icon: ReactNode }[];
  logout: () => void;
}) {
  return (
    <aside className="sidebar">
      <Link to="/" aria-label="На главную">
        <Brand />
      </Link>
      {switcher}
      <nav aria-label="Разделы">
        {items.map((item) => (
          <NavLink key={item.to} to={item.to} end={item.to === "/"}>
            {item.icon}
            {item.label}
          </NavLink>
        ))}
      </nav>
      <UserMenu name={name} role={role} logout={logout} />
    </aside>
  );
}

export function PageHeader({
  title,
  subtitle,
  action,
}: {
  title: string;
  subtitle?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <header className="spread page-header">
      <div>
        <h1>{title}</h1>
        {subtitle && <p>{subtitle}</p>}
      </div>
      {action}
    </header>
  );
}

export function StatCard({
  title,
  value,
  icon,
  detail,
}: {
  title: string;
  value: ReactNode;
  icon: ReactNode;
  detail?: string;
}) {
  return (
    <div className="stat">
      <div>
        {icon}
        {title}
      </div>
      <strong>{value}</strong>
      {detail && <small>{detail}</small>}
    </div>
  );
}

export function CourseCard({
  title,
  icon,
  tone,
  status,
  children,
}: {
  title: ReactNode;
  icon: ReactNode;
  tone: number;
  status: ReactNode;
  children: ReactNode;
}) {
  return (
    <article
      className="course-card panel"
      style={{ "--tone": tone } as CSSProperties}
    >
      <div className="spread">
        <span className={"course-icon tone-" + (tone % 3)}>{icon}</span>
        {status}
      </div>
      <h3>{title}</h3>
      {children}
    </article>
  );
}

export function QuizQuestion({
  number,
  label,
  ...props
}: RadioProps & { number: number }) {
  return (
    <article className="panel question">
      <RadioGroup {...props} label={number + ". " + label} />
    </article>
  );
}

export function UserMenu({
  name,
  role,
  logout,
}: {
  name: string;
  role: string;
  logout: () => void;
}) {
  return (
    <div className="account">
      <Avatar name={name} />
      <div>
        <strong>{name}</strong>
        <small>{role}</small>
      </div>
      <Button variant="quiet" onClick={logout} aria-label="Выйти" title="Выйти">
        <LogOut size={18} />
      </Button>
    </div>
  );
}
