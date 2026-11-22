"use client";

import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useFieldArray, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Plus, Trash2 } from "lucide-react";
import { request, teamPath } from "@/shared/api/client";
import { useCommand } from "@/shared/api/use-command";
import type { Project } from "@/shared/api/types";
import { serverErrors } from "@/shared/lib/forms";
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
import { useTeam } from "@/features/teams/context";
import s from "./projects.module.css";

const schema = z.object({
  name: z.string().trim().min(1, "Введите название проекта").max(200),
  description: z.string().trim().min(1, "Введите описание проекта").max(5000),
  repositories: z
    .array(
      z.object({
        name: z.string().trim().min(1, "Введите название").max(200),
        url: z
          .url("Введите корректный URL")
          .refine((value) => value.startsWith("https://"), "Используйте HTTPS"),
      }),
    )
    .max(20),
});
type Values = z.infer<typeof schema>;

function Editor({ initial: source }: { initial?: Project }) {
  const [initial, setInitial] = useState(source);
  const team = useTeam();
  const cache = useQueryClient();
  const { navigate, discard } = useNavigation();
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: initial
      ? { name: initial.name, description: initial.description, repositories: initial.repositories }
      : { name: "", description: "", repositories: [] },
  });
  const repositories = useFieldArray({ control: form.control, name: "repositories" });
  useUnsavedChanges(form.formState.isDirty);
  const command = useCommand(
    (values: Values, key: string) =>
      request<Project>(`${teamPath(team.id)}/projects${initial ? `/${initial.id}` : ""}`, {
        method: initial ? "PUT" : "POST",
        body: { ...values, ...(initial ? { expected_revision: initial.revision } : {}) },
        key,
      }),
    async () => {
      form.reset();
      await cache.invalidateQueries({ queryKey: ["team", team.id, "projects"] });
      navigate(`/teams/${team.id}/projects`, true);
    },
    initial?.revision,
  );
  if (team.archived) return <Alert info>Команда в архиве. Редактирование недоступно.</Alert>;
  return (
    <Card className={s.formWidth}>
      <form
        className={ui.form}
        onSubmit={form.handleSubmit(async (values) => {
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
            Проект изменён другим участником.{" "}
            <Button
              type="button"
              variant="ghost"
              disabled={command.isPending}
              onClick={() =>
                discard(() => {
                  setInitial(source);
                  form.reset({
                    name: source.name,
                    description: source.description,
                    repositories: source.repositories,
                  });
                }, form.formState.isDirty)
              }
            >
              Загрузить актуальную версию
            </Button>
          </Alert>
        )}

        <Field label="Название проекта" error={form.formState.errors.name?.message}>
          <input autoFocus {...form.register("name")} />
        </Field>
        <Field label="Описание" error={form.formState.errors.description?.message}>
          <textarea {...form.register("description")} />
        </Field>
        <h2>Репозитории</h2>
        {repositories.fields.map((field, index) => (
          <div className={s.repository} key={field.id}>
            <Field
              label="Название"
              error={form.formState.errors.repositories?.[index]?.name?.message}
            >
              <input {...form.register(`repositories.${index}.name`)} />
            </Field>
            <Field
              label="Ссылка HTTPS"
              error={form.formState.errors.repositories?.[index]?.url?.message}
            >
              <input
                type="url"
                {...form.register(`repositories.${index}.url`)}
                placeholder="https://…"
              />
            </Field>
            <Button
              type="button"
              variant="ghost"
              aria-label="Удалить репозиторий"
              onClick={() => repositories.remove(index)}
            >
              <Trash2 size={16} />
            </Button>
          </div>
        ))}
        <div>
          <Button
            type="button"
            variant="secondary"
            disabled={repositories.fields.length >= 20}
            onClick={() => repositories.append({ name: "", url: "" })}
          >
            <Plus size={15} />
            Добавить репозиторий
          </Button>
        </div>
        <div className={ui.divider} />
        <div className={ui.actions}>
          <Button type="submit" loading={command.isPending}>
            {initial ? "Сохранить изменения" : "Создать проект"}
          </Button>
          <Button
            type="button"
            variant="ghost"
            onClick={() => navigate(`/teams/${team.id}/projects`)}
          >
            Отмена
          </Button>
        </div>
      </form>
    </Card>
  );
}

export function ProjectForm({ projectId }: { projectId?: string }) {
  const team = useTeam();
  const query = useQuery({
    queryKey: ["team", team.id, "projects", projectId],
    queryFn: ({ signal }) =>
      request<Project>(`${teamPath(team.id)}/projects/${projectId}`, { signal }),
    enabled: !!projectId,
  });
  return (
    <>
      <PageHeader
        title={projectId ? "Редактирование проекта" : "Новый проект"}
        actions={
          <ActionLink href={`/teams/${team.id}/projects`} variant="ghost">
            К проектам
          </ActionLink>
        }
      />
      {projectId && query.isPending ? (
        <Loading />
      ) : query.error ? (
        <Problem error={query.error} />
      ) : (
        <Editor key={projectId ?? "new"} initial={query.data} />
      )}
    </>
  );
}
