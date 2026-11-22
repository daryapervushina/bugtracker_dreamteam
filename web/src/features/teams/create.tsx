"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { request } from "@/shared/api/client";
import { useCommand } from "@/shared/api/use-command";
import type { Team } from "@/shared/api/types";
import { useSession } from "@/shared/auth/session";
import { browserTimeZone, serverErrors } from "@/shared/lib/forms";
import { Button, Card, ErrorMessage, Field, PageHeader, ui } from "@/shared/ui";
import { useNavigation, useUnsavedChanges } from "@/shared/ui/unsaved";
import s from "./teams.module.css";

const schema = z.object({
  name: z.string().trim().min(1, "Введите название команды").max(200),
  time_zone: z.string().min(1),
});
type Input = z.infer<typeof schema>;

export function TeamCreate() {
  const { reload } = useSession();
  const { navigate } = useNavigation();
  const form = useForm<Input>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", time_zone: browserTimeZone() },
  });
  useUnsavedChanges(form.formState.isDirty);
  const command = useCommand(
    (values: Input, key: string) => request<Team>("/teams", { method: "POST", body: values, key }),
    async (team) => {
      await reload();
      form.reset();
      navigate(`/teams/${team.id}/projects`, true);
    },
  );

  return (
    <>
      <PageHeader title="Создание команды" />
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
          <Field label="Название команды" error={form.formState.errors.name?.message}>
            <input autoFocus {...form.register("name")} />
          </Field>
          <div className={ui.actions}>
            <Button type="submit" loading={command.isPending}>
              Создать команду
            </Button>
            <Button type="button" variant="ghost" onClick={() => navigate("/teams")}>
              Отмена
            </Button>
          </div>
        </form>
      </Card>
    </>
  );
}
