"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useQueryClient } from "@tanstack/react-query";
import { request, teamPath } from "@/shared/api/client";
import { useCommand } from "@/shared/api/use-command";
import type { Member, Team } from "@/shared/api/types";
import { useSession } from "@/shared/auth/session";
import { serverErrors } from "@/shared/lib/forms";
import { roles } from "@/shared/lib/labels";
import {
  Alert,
  Button,
  Card,
  Dialog,
  ErrorMessage,
  Field,
  Loading,
  PageHeader,
  Problem,
  ui,
} from "@/shared/ui";
import { useNavigation, useUnsavedChanges } from "@/shared/ui/unsaved";
import { useMembers, useTeam } from "./context";
import s from "./teams.module.css";

const metadata = z.object({
  name: z.string().trim().min(1, "Введите название").max(200),
  time_zone: z.string().min(1),
});
type TeamValues = z.infer<typeof metadata>;
type Operation = {
  kind: "add" | "member" | "remove" | "archive" | "restore" | "leave";
  revision: number;
  member?: Member;
};

function MetadataForm({ initial }: { initial: Team }) {
  const team = useTeam();
  const { reload } = useSession();
  const cache = useQueryClient();
  const [revision, setRevision] = useState(initial.revision);
  const [savedMetadata, setSavedMetadata] = useState<TeamValues>({
  name: initial.name,
  time_zone: initial.time_zone,
});
  const form = useForm<TeamValues>({
    resolver: zodResolver(metadata),
    defaultValues: { name: initial.name, time_zone: initial.time_zone },
  });

  const metadataUnchanged =
    team.name === savedMetadata.name &&
    team.time_zone === savedMetadata.time_zone;

  const effectiveRevision =
    team.revision > revision && metadataUnchanged
      ? team.revision
      : revision;
  useUnsavedChanges(form.formState.isDirty);
  const command = useCommand(
    (values: TeamValues, key: string) =>
      request<Team>(teamPath(team.id), {
        method: "PUT",
        body: { ...values, expected_revision: effectiveRevision },
        key,
      }),
    async (updated) => {
      setRevision(updated.revision);
      setSavedMetadata({
        name: updated.name,
        time_zone: updated.time_zone,
      });
      form.reset({ name: updated.name, time_zone: updated.time_zone });
      await cache.invalidateQueries({ queryKey: ["team", team.id] });
      await reload();
    },
    effectiveRevision,
  );
  return (
    <form
      className={ui.form}
      onSubmit={form.handleSubmit(async (values) => {
        try {
          await command.mutateAsync(values);
        } catch (e) {
          serverErrors(e, form.setError);
        }
      })}
      noValidate
    >
      <h2>Общие настройки</h2>
      <ErrorMessage error={command.error} />
      {team.revision > effectiveRevision && (
        <Alert info>
          Команда изменена.{" "}
          <Button
            type="button"
            variant="ghost"
            onClick={() => {
              form.reset({ name: team.name, time_zone: team.time_zone });
              setSavedMetadata({
                name: team.name,
                time_zone: team.time_zone,
          });
              setRevision(team.revision);
            }}
          >
            Загрузить актуальные данные
          </Button>
        </Alert>
      )}
      <Field label="Название команды" error={form.formState.errors.name?.message}>
        <input {...form.register("name")} disabled={!team.is_owner || team.archived} />
      </Field>
      {team.is_owner && !team.archived && (
        <div>
          <Button
            type="submit"
            loading={command.isPending}
            disabled={!form.formState.isDirty || team.revision > effectiveRevision}
          >
            Сохранить изменения
          </Button>
        </div>
      )}
    </form>
  );
}

function TeamOperation({ operation, close }: { operation: Operation; close: () => void }) {
  const team = useTeam();
  const cache = useQueryClient();
  const { profile, reload } = useSession();
  const { navigate, discard } = useNavigation();
  const form = useForm({
    defaultValues: {
      email: "",
      tester: operation.member?.roles.includes("TESTER") ?? true,
      developer: operation.member?.roles.includes("DEVELOPER") ?? false,
      owner: operation.member?.is_owner ?? false,
    },
  });
  useUnsavedChanges(form.formState.isDirty);
  const titles = {
    add: "Добавить участника",
    member: "Изменить права участника",
    remove: "Удалить участника?",
    archive: "Архивировать команду?",
    restore: "Восстановить команду?",
    leave: "Покинуть команду?",
  };
  const command = useCommand(
    async (
      values: { email: string; tester: boolean; developer: boolean; owner: boolean },
      key: string,
    ) => {
      const base = teamPath(team.id);
      const expected_revision = operation.revision;
      const selected = [values.tester ? "TESTER" : "", values.developer ? "DEVELOPER" : ""].filter(
        Boolean,
      );
      if (operation.kind === "add" || operation.kind === "member")
        return request(`${base}/members${operation.member ? `/${operation.member.user_id}` : ""}`, {
          method: operation.member ? "PUT" : "POST",
          body: {
            expected_revision,
            ...(operation.member ? {} : { email: values.email }),
            roles: selected,
            is_owner: values.owner,
          },
          key,
        });
      if (operation.kind === "remove")
        return request(`${base}/members/${operation.member!.user_id}`, {
          method: "DELETE",
          body: { expected_revision },
          key,
        });
      return request(`${base}/${operation.kind}`, {
        method: "POST",
        body: { expected_revision },
        key,
      });
    },
    async () => {
      form.reset();
      close();
      await cache.invalidateQueries({ queryKey: ["team", team.id] });
      await reload();
      if (
        operation.kind === "leave" ||
        (operation.kind === "remove" && operation.member?.user_id === profile?.id)
      )
        navigate("/teams", true);
    },
  );
  const editing = operation.kind === "add" || operation.kind === "member";
  return (
    <Dialog
      open
      onClose={() => {
        if (!command.isPending) discard(close, form.formState.isDirty);
      }}
      title={titles[operation.kind]}
      description={
        operation.member ? `${operation.member.name} · ${operation.member.email ?? ""}` : undefined
      }
    >
      <form className={ui.form} onSubmit={form.handleSubmit((values) => command.mutate(values))}>
        <ErrorMessage error={command.error} />
        {editing ? (
          <>
            {operation.kind === "add" && (
              <Field label="Электронная почта">
                <input type="email" required {...form.register("email")} />
              </Field>
            )}
            <fieldset className={ui.form}>
              <legend>Роли</legend>
              <label className={ui.checkbox}>
                <input type="checkbox" {...form.register("tester")} />
                Тестировщик
              </label>
              <label className={ui.checkbox}>
                <input type="checkbox" {...form.register("developer")} />
                Разработчик
              </label>
              <label className={ui.checkbox}>
                <input type="checkbox" {...form.register("owner")} />
                Владелец команды
              </label>
            </fieldset>
          </>
        ) : (
          <p>
            {operation.kind === "archive"
              ? "Команда станет доступна только для чтения."
              : operation.kind === "restore"
                ? "Изменения снова станут доступны."
                : "Доступ к команде будет прекращён."}
          </p>
        )}
        <div className={ui.actions}>
          <Button
            type="submit"
            loading={command.isPending}
            variant={editing || operation.kind === "restore" ? "primary" : "danger"}
          >
            {editing ? "Сохранить" : "Подтвердить"}
          </Button>
          <Button
            type="button"
            variant="ghost"
            disabled={command.isPending}
            onClick={() => discard(close, form.formState.isDirty)}
          >
            Отмена
          </Button>
        </div>
      </form>
    </Dialog>
  );
}

export function TeamSettings() {
  const team = useTeam();
  const members = useMembers();
  const [operation, setOperation] = useState<Operation | null>(null);
  if (members.isPending) return <Loading />;
  if (members.error) return <Problem error={members.error} retry={() => void members.refetch()} />;
  const open = (kind: Operation["kind"], member?: Member) =>
    setOperation({ kind, member, revision: members.data.revision });
  return (
    <>
      <PageHeader title="Команда и участники" />
      <div className={ui.stack}>
        {team.archived && <Alert info>Команда в архиве. Доступно только чтение.</Alert>}
        <Card className={s.formWidth}>
          <MetadataForm initial={team} />
        </Card>
        <Card>
          <PageHeader
            title="Участники"
            actions={
              team.is_owner &&
              !team.archived && <Button onClick={() => open("add")}>Добавить участника</Button>
            }
          />
          <div className={ui.tableWrap}>
            <table className={ui.table}>
              <thead>
                <tr>
                  <th>Имя и почта</th>
                  <th>Роли</th>
                  <th>Доступ</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {members.data.items.map((member) => (
                  <tr key={member.user_id}>
                    <td>
                      <strong>{member.name}</strong>
                      <div className={ui.muted}>
                        {member.email}
                        {!member.active && " · Выбыл из команды"}
                      </div>
                    </td>
                    <td>{member.roles.map((role) => roles[role]).join(", ") || "Без ролей"}</td>
                    <td>{member.is_owner ? "Владелец" : "Участник"}</td>
                    <td>
                      {team.is_owner && !team.archived && member.active && (
                        <div className={ui.actions}>
                          <Button variant="ghost" onClick={() => open("member", member)}>
                            Изменить
                          </Button>
                          <Button variant="danger" onClick={() => open("remove", member)}>
                            Удалить
                          </Button>
                        </div>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
        <Card>
          <h2>Управление командой</h2>
          <div className={ui.actions}>
            {team.is_owner && (
              <Button
                variant={team.archived ? "secondary" : "danger"}
                onClick={() => open(team.archived ? "restore" : "archive")}
              >
                {team.archived ? "Восстановить команду" : "Архивировать команду"}
              </Button>
            )}
            <Button variant="ghost" onClick={() => open("leave")}>
              Покинуть команду
            </Button>
          </div>
        </Card>
      </div>
      {operation && <TeamOperation operation={operation} close={() => setOperation(null)} />}
    </>
  );
}
