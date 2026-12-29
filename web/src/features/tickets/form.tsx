"use client";

import { useState } from "react";
import { useSearchParams } from "next/navigation";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Plus, Trash2 } from "lucide-react";
import { apiResponse, request, teamPath } from "@/shared/api/client";
import { useCommand } from "@/shared/api/use-command";
import type { Attachment, Ticket } from "@/shared/api/types";
import { serverErrors } from "@/shared/lib/forms";
import { toLocalInput, toUTC, validateFutureDeadline } from "@/shared/lib/dates";
import { priorities } from "@/shared/lib/labels";
import {
  ActionLink,
  Alert,
  Button,
  Card,
  ErrorMessage,
  Field,
  Loading,
  PageHeader,
  Problem,
  ui,
} from "@/shared/ui";
import { useNavigation, useUnsavedChanges } from "@/shared/ui/unsaved";
import { useTeam, useMembers } from "@/features/teams/context";
import { useProjects } from "@/features/projects/queries";
import { FileList } from "./files";
import { FilePicker } from "./file-picker";
import s from "./tickets.module.css";

const text = z.string().trim().min(1, "Обязательное поле").max(5000, "Не более 5000 символов");
const schema = z.object({
  project_id: z.string().min(1, "Выберите проект"),
  title: text.max(200, "Не более 200 символов"),
  description: text,
  expected_result: text,
  actual_result: text,
  priority: z.enum(["CRITICAL", "HIGH", "MEDIUM", "LOW"]),
  planning_reason: z.string().trim().max(5000),
  deadline: z.string(),
  assignee_id: z.string(),
  steps: z
    .array(z.object({ text: z.string().trim().min(1, "Опишите шаг").max(1000) }))
    .min(1)
    .max(50),
});
type Values = z.infer<typeof schema>;

function Editor({ initial: source }: { initial?: Ticket }) {
  const [initial, setInitial] = useState(source);
  const team = useTeam();
  const members = useMembers();
  const projects = useProjects();
  const search = useSearchParams();
  const cache = useQueryClient();
  const { navigate, discard } = useNavigation();
  const [files, setFiles] = useState<Attachment[]>(initial?.attachments ?? []);
  const [uploading, setUploading] = useState(false);
  const [uploadError, setUploadError] = useState<unknown>(null);
  const [filesDirty, setFilesDirty] = useState(false);
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: initial
      ? {
          ...initial,
          deadline: toLocalInput(initial.deadline, team.time_zone),
          assignee_id: initial.assignee_id ?? "",
          steps: initial.steps.map((text) => ({ text })),
        }
      : {
          project_id: search.get("project_id") ?? "",
          title: "",
          description: "",
          expected_result: "",
          actual_result: "",
          priority: "MEDIUM",
          planning_reason: "",
          deadline: "",
          assignee_id: "",
          steps: [{ text: "" }],
        },
  });
  const steps = useFieldArray({ control: form.control, name: "steps" });
  const projectId = useWatch({ control: form.control, name: "project_id" });
  useUnsavedChanges(form.formState.isDirty || filesDirty || uploading);
  const command = useCommand(
    async (values: Values, key: string) => {
      const { project_id, assignee_id, ...input } = values;
      return request<Ticket>(
        initial
          ? `${teamPath(team.id)}/tickets/${initial.id}`
          : `${teamPath(team.id)}/projects/${project_id}/tickets`,
        {
          method: initial ? "PUT" : "POST",
          body: {
            ...input,
            steps: input.steps.map((step) => step.text),
            deadline: initial?.current_cycle.first_submitted_at
              ? initial.deadline
              : toUTC(input.deadline, team.time_zone),
            attachment_ids: files.map((file) => file.id),
            ...(initial
              ? { expected_revision: initial.revision }
              : { assignee_id: assignee_id || null }),
          },
          key,
        },
      );
    },
    async (ticket) => {
      form.reset();
      setFilesDirty(false);
      await cache.invalidateQueries({ queryKey: ["team", team.id, "tickets"] });
      navigate(`/teams/${team.id}/tickets/${ticket.id}`, true);
    },
    {
      attachment_ids: files.map((file) => file.id),
      revision: initial?.revision,
      time_zone: team.time_zone,
    },
  );
  const upload = async (selected: globalThis.FileList | null) => {
    if (!selected?.length) return;
    setUploadError(null);
    setUploading(true);
    try {
      if (selected.length + files.length > 10)
        throw new Error("Можно прикрепить не более 10 файлов.");
      for (const file of Array.from(selected)) {
        if (file.size > 20 * 1024 * 1024)
          throw new Error(`${file.name}: размер должен быть не больше 20 МБ.`);
        const body = new FormData();
        body.append("file", file);
        const response = await apiResponse(`${teamPath(team.id)}/projects/${projectId}/uploads`, {
          method: "POST",
          body,
        });
        const uploaded = (await response.json()) as Attachment;
        setFiles((current) => [...current, uploaded]);
        setFilesDirty(true);
      }
    } catch (error) {
      setUploadError(error);
    } finally {
      setUploading(false);
    }
  };
  if (
    team.archived ||
    !team.roles.includes("TESTER") ||
    (initial && !initial.available_actions.includes("edit"))
  )
    return <Alert info>Изменение описания тикета сейчас недоступно.</Alert>;
  return (
    <Card className={s.formWidth}>
      <form
        className={ui.form}
        onSubmit={form.handleSubmit(async (values) => {
          if (
            !initial ||
              values.deadline !== toLocalInput(initial.deadline, team.time_zone)
          ) {
            const deadlineError = validateFutureDeadline(values.deadline, team.time_zone);

          if (deadlineError !== true) {
            form.setError("deadline", {
              type: "validate",
              message: deadlineError,
            });
            return;
          }
        }

        try {
          await command.mutateAsync(values);
       } catch (error) {
          serverErrors(error, form.setError);
      }
    })}
        noValidate
      >
        <ErrorMessage error={command.error} />
        {source && initial && source.revision !== initial.revision && (
          <Alert info>
            Тикет изменён другим участником.{" "}
            <Button
              type="button"
              variant="ghost"
              disabled={uploading || command.isPending}
              onClick={() =>
                discard(() => {
                  setInitial(source);
                  form.reset({
                    ...source,
                    deadline: toLocalInput(source.deadline, team.time_zone),
                    assignee_id: source.assignee_id ?? "",
                    steps: source.steps.map((text) => ({ text })),
                  });
                  setFiles(source.attachments);
                  setFilesDirty(false);
                }, form.formState.isDirty || filesDirty)
              }
            >
              Загрузить актуальную версию
            </Button>
          </Alert>
        )}

        <Field label="Проект" error={form.formState.errors.project_id?.message}>
          <select
            {...form.register("project_id")}
            value={projectId}
            disabled={!!initial || files.length > 0 || uploading}
          >
            <option value="">Выберите проект</option>
            {projects.data?.map((project) => (
              <option key={project.id} value={project.id}>
                {project.name}
              </option>
            ))}
          </select>
        </Field>
        <ErrorMessage error={projects.error} />
        <Field label="Название тикета" error={form.formState.errors.title?.message}>
          <input autoFocus {...form.register("title")} />
        </Field>
        <Field label="Описание проблемы" error={form.formState.errors.description?.message}>
          <textarea {...form.register("description")} />
        </Field>
        <section className={ui.stack}>
          <h2>Шаги воспроизведения</h2>
          {steps.fields.map((field, index) => (
            <div className={ui.row} key={field.id}>
              <Field
                label={`Шаг ${index + 1}`}
                error={form.formState.errors.steps?.[index]?.text?.message}
              >
                <input {...form.register(`steps.${index}.text`)} />
              </Field>
              <Button
                type="button"
                variant="ghost"
                disabled={steps.fields.length <= 1}
                onClick={() => steps.remove(index)}
                aria-label={`Удалить шаг ${index + 1}`}
              >
                <Trash2 size={15} />
              </Button>
            </div>
          ))}
          <div>
            <Button
              type="button"
              variant="secondary"
              disabled={steps.fields.length >= 50}
              onClick={() => steps.append({ text: "" })}
            >
              <Plus size={14} />
              Добавить шаг
            </Button>
          </div>
        </section>
        <div className={ui.formGrid}>
          <Field label="Ожидаемый результат" error={form.formState.errors.expected_result?.message}>
            <textarea {...form.register("expected_result")} />
          </Field>
          <Field label="Фактический результат" error={form.formState.errors.actual_result?.message}>
            <textarea {...form.register("actual_result")} />
          </Field>
        </div>
        <div className={ui.formGrid}>
          <Field label="Приоритет">
            <select {...form.register("priority")}>
              {Object.entries(priorities).map(([key, value]) => (
                <option key={key} value={key}>
                  {value}
                </option>
              ))}
            </select>
          </Field>
          {!initial && (
            <Field label="Исполнитель">
              <select {...form.register("assignee_id")}>
                <option value="">Не назначен</option>
                {members.data?.items
                  .filter((member) => member.active && member.roles.includes("DEVELOPER"))
                  .map((member) => (
                    <option key={member.user_id} value={member.user_id}>
                      {member.name}
                    </option>
                  ))}
              </select>
            </Field>
          )}
          <Field
            label="Плановый срок"
            hint={
              initial?.current_cycle.first_submitted_at
                ? "Срок зафиксирован первой передачей."
                : undefined
            }
            error={form.formState.errors.deadline?.message}
          >
            <input
              type="datetime-local"
              {...form.register("deadline")}
              disabled={!!initial?.current_cycle.first_submitted_at}
            />
          </Field>
        </div>
        <Field label="Обоснование плана" error={form.formState.errors.planning_reason?.message}>
          <textarea {...form.register("planning_reason")} />
        </Field>
        <section className={ui.stack}>
          <h2 className={s.attachmentsTitle}>Вложения</h2>
          {files.length > 0 && (
            <FileList
              files={files}
              draftIds={files
                .filter((file) => !initial?.attachments.some((saved) => saved.id === file.id))
                .map((file) => file.id)}
              teamId={team.id}
              ticketId={initial?.id}
              remove={(id) => {
                setFiles(files.filter((file) => file.id !== id));
                setFilesDirty(true);
              }}
            />
          )}
          <ErrorMessage error={uploadError} />
          <FilePicker
            disabled={!projectId || files.length >= 10}
            loading={uploading}
            disabledReason={!projectId ? "Сначала выберите проект" : undefined}
            onSelect={upload}
          />
        </section>
        <div className={ui.actions}>
          <Button type="submit" loading={command.isPending} disabled={uploading}>
            {initial ? "Сохранить изменения" : "Создать тикет"}
          </Button>
          <Button
            type="button"
            variant="ghost"
            onClick={() =>
              navigate(
                initial ? `/teams/${team.id}/tickets/${initial.id}` : `/teams/${team.id}/tickets`,
              )
            }
          >
            Отмена
          </Button>
        </div>
      </form>
    </Card>
  );
}

export function TicketForm({ ticketId }: { ticketId?: string }) {
  const team = useTeam();
  const query = useQuery({
    queryKey: ["team", team.id, "tickets", ticketId],
    queryFn: ({ signal }) =>
      request<Ticket>(`${teamPath(team.id)}/tickets/${ticketId}`, { signal }),
    enabled: !!ticketId,
  });
  return (
    <>
      <PageHeader
        title={ticketId ? "Редактирование тикета" : "Новый тикет"}
        actions={
          <ActionLink href={`/teams/${team.id}/tickets`} variant="ghost">
            К очереди
          </ActionLink>
        }
      />
      {ticketId && query.isPending ? (
        <Loading />
      ) : query.error ? (
        <Problem error={query.error} />
      ) : (
        <Editor key={ticketId ?? "new"} initial={query.data} />
      )}
    </>
  );
}
