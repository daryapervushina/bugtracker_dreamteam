"use client";

import * as Primitive from "@radix-ui/react-dialog";
import { AlertCircle, Inbox, LoaderCircle, X } from "lucide-react";
import Link from "next/link";
import {
  cloneElement,
  useId,
  type ButtonHTMLAttributes,
  type ReactElement,
  type ReactNode,
} from "react";
import { priorities, statuses } from "@/shared/lib/labels";
import s from "./ui.module.css";

export { s as ui };

export function Button({
  variant = "primary",
  loading = false,
  className = "",
  children,
  disabled,
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "ghost" | "danger";
  loading?: boolean;
}) {
  return (
    <button
      {...props}
      disabled={disabled || loading}
      className={`${s.button} ${s[variant]} ${className}`}
    >
      {loading && <LoaderCircle size={15} className={s.spinner} aria-hidden="true" />}
      {children}
    </button>
  );
}

export function ActionLink({
  href,
  children,
  variant = "primary",
}: {
  href: string;
  children: ReactNode;
  variant?: "primary" | "secondary" | "ghost";
}) {
  return (
    <Link href={href} className={`${s.button} ${s[variant]}`}>
      {children}
    </Link>
  );
}

export function PageHeader({ title, actions }: { title: string; actions?: ReactNode }) {
  return (
    <header className={s.header}>
      <div>
        <h1>{title}</h1>
      </div>
      {actions && <div className={s.actions}>{actions}</div>}
    </header>
  );
}

export function Card({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <section className={`${s.card} ${className}`}>{children}</section>;
}

export function Field({
  label,
  error,
  hint,
  children,
}: {
  label: string;
  error?: string;
  hint?: string;
  children: ReactNode;
}) {
  const generatedId = useId();
  const child = children as ReactElement<{
    id?: string;
    "aria-describedby"?: string;
    "aria-invalid"?: boolean;
  }>;
  const id = child.props.id ?? generatedId;
  const description =
    [child.props["aria-describedby"], hint ? `${id}-hint` : "", error ? `${id}-error` : ""]
      .filter(Boolean)
      .join(" ") || undefined;
  return (
    <div className={s.field}>
      <label htmlFor={id}>{label}</label>
      {cloneElement(child, { id, "aria-describedby": description, "aria-invalid": !!error })}
      {hint && <small id={`${id}-hint`}>{hint}</small>}
      {error && (
        <span id={`${id}-error`} role="alert" className={s.fieldError}>
          {error}
        </span>
      )}
    </div>
  );
}

export function Alert({ children, info = false }: { children: ReactNode; info?: boolean }) {
  return (
    <div role={info ? "status" : "alert"} className={`${s.alert} ${info ? s.info : ""}`}>
      <AlertCircle size={18} />
      <div>{children}</div>
    </div>
  );
}

export function ErrorMessage({ error }: { error: unknown }) {
  if (!error) return null;
  return <Alert>{error instanceof Error ? error.message : "Не удалось выполнить запрос"}</Alert>;
}

export function Loading({ text = "Загружаем данные…" }: { text?: string }) {
  return (
    <div className={s.loading} role="status">
      <LoaderCircle size={20} className={s.spinner} />
      {text}
    </div>
  );
}

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className={s.empty}>
      <div className={s.emptyIcon}>
        <Inbox size={27} />
      </div>
      <h2>{title}</h2>
      {description && <p>{description}</p>}
      {action}
    </div>
  );
}

export function Badge({ value, label }: { value: string; label?: string }) {
  return (
    <span className={s.badge} data-status={value}>
      {label ?? statuses[value] ?? priorities[value] ?? value}
    </span>
  );
}

export function Dialog({
  open,
  onClose,
  title,
  description,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  description?: string;
  children: ReactNode;
}) {
  return (
    <Primitive.Root
      open={open}
      onOpenChange={(value) => {
        if (!value) onClose();
      }}
    >
      <Primitive.Portal>
        <Primitive.Overlay className={s.overlay} />
        <Primitive.Content className={s.dialog}>
          <Primitive.Title className={s.dialogTitle}>{title}</Primitive.Title>
          <Primitive.Description className={description ? s.dialogDescription : s.srOnly}>
            {description ?? title}
          </Primitive.Description>
          <button type="button" aria-label="Закрыть диалог" className={s.close} onClick={onClose}>
            <X size={17} />
          </button>
          {children}
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  );
}

export function Problem({ error, retry }: { error: unknown; retry?: () => void }) {
  return (
    <Card>
      <EmptyState
        title="Не удалось загрузить данные"
        description={
          error instanceof Error ? error.message : "Проверьте соединение и попробуйте ещё раз."
        }
        action={retry && <Button onClick={retry}>Повторить загрузку</Button>}
      />
    </Card>
  );
}
