"use client";

import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { useQueryClient } from "@tanstack/react-query";
import { Plus, Trash2 } from "lucide-react";
import { request, teamPath } from "@/shared/api/client";
import { useCommand } from "@/shared/api/use-command";
import type { Ticket } from "@/shared/api/types";
import { serverErrors } from "@/shared/lib/forms";
import { toUTC, validateFutureDeadline } from "@/shared/lib/dates";
import { Alert, Button, Dialog, ErrorMessage, Field, ui } from "@/shared/ui";
import { useNavigation, useUnsavedChanges } from "@/shared/ui/unsaved";
import { useTeam, useMembers } from "@/features/teams/context";
import s from "./tickets.module.css";

type Values = {
  user_id: string;
  links: { kind: "COMMIT" | "MR_PR"; url: string }[];
  build: string;
  tag: string;
  comment: string;
  result: "ACCEPTED" | "RETURNED";
  reason: string;
  deadline: string;
  planning_reason: string;
  version: string;
  published_date: string;
  url: string;
  published: boolean;
};
export const actionLabels: Record<string, string> = {
  assign: "Назначить исполнителя",
  change_reviewer: "Сменить проверяющего",
  start: "Взять в работу",
  submit: "Передать на проверку",
  review: "Проверить исправление",
  reopen: "Переоткрыть тикет",
  record_release: "Добавить релиз",
};

export function TicketAction({
  ticket,
  action,
  close,
}: {
  ticket: Ticket;
  action: string;
  close: () => void;
}) {
  const team = useTeam();
  const members = useMembers();
  const cache = useQueryClient();
  const { discard } = useNavigation();
  const form = useForm<Values>({
    defaultValues: {
      user_id: (action === "assign" ? ticket.assignee_id : ticket.reviewer_id) ?? "",
      links: [{ kind: "COMMIT", url: "" }],
      build: "",
      tag: "",
      comment: "",
      result: "ACCEPTED",
      reason: "",
      deadline: "",
      planning_reason: "",
      version: "",
      published_date: new Intl.DateTimeFormat("en-CA", { timeZone: team.time_zone }).format(
        new Date(),
      ),
      url: "",
      published: false,
    },
  });
  const links = useFieldArray({ control: form.control, name: "links" });
  const result = useWatch({ control: form.control, name: "result" });
  useUnsavedChanges(form.formState.isDirty);
  const command = useCommand(
    async (values: Values, key: string) => {
      const base = `${teamPath(team.id)}/tickets/${ticket.id}`;
      const expected_revision = ticket.revision;
      let path = "",
        method = "POST",
        body: object = { expected_revision };
      if (action === "assign") {
        path = "/assignee";
        method = "PUT";
        body = { expected_revision, assignee_id: values.user_id || null };
      }
      if (action === "change_reviewer") {
        path = "/reviewer";
        method = "PUT";
        body = { expected_revision, reviewer_id: values.user_id };
      }
      if (action === "start") path = "/start";
      if (action === "submit") {
        path = "/attempts";
        body = {
          expected_revision,
          links: values.links,
          build: values.build,
          tag: values.tag,
          comment: values.comment,
        };
      }
      if (action === "review") {
        path = `/attempts/${ticket.latest_attempt!.id}/review`;
        body = { expected_revision, result: values.result, reason: values.reason };
      }
      if (action === "reopen") {
        path = "/reopen";
        body = {
          expected_revision,
          reason: values.reason,
          deadline: toUTC(values.deadline, team.time_zone),
          planning_reason: values.planning_reason,
        };
      }
      if (action === "record_release") {
        path = `/cycles/${ticket.current_cycle.id}/release`;
        body = {
          expected_revision,
          version: values.version,
          published_date: values.published_date,
          url: values.url,
          published: values.published,
        };
      }
      return request<Ticket>(base + path, { method, body, key });
    },
    async () => {
      form.reset();
      close();
      await cache.invalidateQueries({ queryKey: ["team", team.id] });
    },
    team.time_zone,
  );
  const cancel = () => {
    if (!command.isPending) discard(close, form.formState.isDirty);
  };
  return (
    <Dialog
      open
      onClose={cancel}
      title={actionLabels[action]}
      description={`BUG-${ticket.number} · ${ticket.title}`}
    >
      <form
        className={ui.form}
        onSubmit={form.handleSubmit(async (values) => {
          try {
            await command.mutateAsync(values);
          } catch (error) {
            serverErrors(error, form.setError);
          }
        })}
      >
        <ErrorMessage error={command.error} />
        {(action === "assign" || action === "change_reviewer") && (
          <Field
            label={action === "assign" ? "Исполнитель" : "Проверяющий"}
            error={form.formState.errors.user_id?.message}
          >
            <select
              {...form.register("user_id", {
                required: action !== "assign" && "Выберите проверяющего",
              })}
            >
              {action === "assign" && <option value="">Не назначен</option>}
              {members.data?.items
                .filter(
                  (member) =>
                    member.active &&
                    member.roles.includes(action === "assign" ? "DEVELOPER" : "TESTER"),
                )
                .map((member) => (
                  <option key={member.user_id} value={member.user_id}>
                    {member.name}
                  </option>
                ))}
            </select>
          </Field>
        )}
        {action === "submit" && (
          <>
            <h2>Ссылки на исправление</h2>
            {links.fields.map((link, index) => (
              <div className={s.linkRow} key={link.id}>
                <Field label="Тип">
                  <select
                    {...form.register(`links.${index}.kind`, {
                      onChange: () => {
                        form.clearErrors(`links.${index}.url`);
                        command.reset();
                    },
                  })}
                  >
                    <option value="COMMIT">Коммит</option>
                    <option value="MR_PR">MR / PR</option>
                  </select>
                </Field>
                <Field
                  label="Ссылка HTTPS"
                  error={form.formState.errors.links?.[index]?.url?.message}
                >
                  <input
                    type="url"
                    {...form.register(`links.${index}.url`, {
                      onChange: () => {
                        form.clearErrors(`links.${index}.url`);
                        command.reset();
                    },
                      required: "Добавьте ссылку",
                      validate: (value) => {
                        try {
                          return new URL(value).protocol === "https:" || "Используйте HTTPS";
                        } catch {
                          return "Введите корректный URL";
                        }
                      },
                    })}
                  />
                </Field>
                <Button
                  type="button"
                  variant="ghost"
                  disabled={links.fields.length === 1}
                  onClick={() => links.remove(index)}
                  aria-label="Убрать ссылку"
                >
                  <Trash2 size={15} />
                </Button>
              </div>
            ))}
            <div>
              <Button
                type="button"
                variant="secondary"
                disabled={links.fields.length >= 20}
                onClick={() => links.append({ kind: "COMMIT", url: "" })}
              >
                <Plus size={14} />
                Добавить ссылку
              </Button>
            </div>
            <div className={ui.formGrid}>
              <Field label="Сборка">
                <input {...form.register("build", { maxLength: 200 })} />
              </Field>
              <Field label="Тег">
                <input {...form.register("tag", { maxLength: 200 })} />
              </Field>
            </div>
            <Field label="Комментарий" error={form.formState.errors.comment?.message}>
              <textarea
                {...form.register("comment", {
                  maxLength: { value: 5000, message: "Не более 5000 символов" },
                })}
              />
            </Field>
            <Alert info>Первая передача фиксирует срок цикла.</Alert>
          </>
        )}
        {action === "review" && (
          <>
            <Field label="Результат проверки">
              <select {...form.register("result")}>
                <option value="ACCEPTED">Принять исправление</option>
                <option value="RETURNED">Вернуть на доработку</option>
              </select>
            </Field>
            <Field
              label={result === "RETURNED" ? "Причина возврата" : "Комментарий (необязательно)"}
              error={form.formState.errors.reason?.message}
            >
              <textarea
                {...form.register("reason", {
                  validate: (value) =>
                    result !== "RETURNED" || !!value.trim() || "Опишите причину возврата",
                  maxLength: { value: 5000, message: "Не более 5000 символов" },
                })}
              />
            </Field>
          </>
        )}
        {action === "reopen" && (
          <>
            <Field label="Причина переоткрытия" error={form.formState.errors.reason?.message}>
              <textarea
                {...form.register("reason", { required: "Укажите причину", maxLength: 5000 })}
              />
            </Field>
            <Field
              label="Новый плановый срок"
              error={form.formState.errors.deadline?.message}
            >
            <input
              type="datetime-local"
              {...form.register("deadline", {
                validate: (value) => validateFutureDeadline(value, team.time_zone),
              })}
            />
            </Field>
            <Field label="Обоснование плана">
              <textarea {...form.register("planning_reason", { maxLength: 5000 })} />
            </Field>
            <Alert info>Начнётся новый цикл без исполнителя.</Alert>
          </>
        )}
        {action === "record_release" && (
          <>
            <Field label="Версия релиза" error={form.formState.errors.version?.message}>
              <input
                {...form.register("version", { required: "Укажите версию", maxLength: 200 })}
              />
            </Field>
            <Field label="Дата публикации" error={form.formState.errors.published_date?.message}>
              <input
                type="date"
                {...form.register("published_date", { required: "Укажите дату" })}
              />
            </Field>
            <Field
              label="Ссылка на релиз (необязательно)"
              error={form.formState.errors.url?.message}
            >
              <input
                type="url"
                {...form.register("url", {
                  validate: (value) => {
                    if (!value) return true;
                    try {
                      return new URL(value).protocol === "https:" || "Используйте HTTPS";
                    } catch {
                      return "Введите корректный URL";
                    }
                  },
                })}
              />
            </Field>
            <label className={ui.checkbox}>
              <input
                type="checkbox"
                {...form.register("published", { required: "Подтвердите публикацию" })}
              />
              Подтверждаю, что релиз опубликован
            </label>
            {form.formState.errors.published && (
              <span role="alert" className={ui.fieldError}>
                {form.formState.errors.published.message}
              </span>
            )}
            <Alert info>Сведения о релизе после сохранения изменить нельзя.</Alert>
          </>
        )}
        <div className={ui.actions}>
          <Button type="submit" loading={command.isPending}>
            {action === "review"
              ? result === "RETURNED"
                ? "Вернуть на доработку"
                : "Принять исправление"
              : action === "start"
                ? "Начать работу"
                : "Сохранить"}
          </Button>
          <Button type="button" variant="ghost" disabled={command.isPending} onClick={cancel}>
            Отмена
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
