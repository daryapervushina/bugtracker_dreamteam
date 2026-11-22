"use client";

import { useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { request, teamPath } from "@/shared/api/client";
import type { TicketPage, TicketSummary } from "@/shared/api/types";
import { useSession } from "@/shared/auth/session";
import { dateTime, toUTC } from "@/shared/lib/dates";
import { statuses, priorities } from "@/shared/lib/labels";
import {
  ActionLink,
  Alert,
  Badge,
  Button,
  Card,
  EmptyState,
  Field,
  Loading,
  PageHeader,
  Problem,
  ui,
} from "@/shared/ui";
import { useNavigation } from "@/shared/ui/unsaved";
import { useMembers, useTeam, memberName } from "@/features/teams/context";
import { useProjects } from "@/features/projects/queries";
import s from "./tickets.module.css";

function Results({ search }: { search: string }) {
  const team = useTeam();
  const members = useMembers();
  const [cursors, setCursors] = useState<string[]>([]);
  const cursor = cursors.at(-1);
  const query = useQuery({
    queryKey: ["team", team.id, "tickets", "queue", search, cursor],
    queryFn: ({ signal }) =>
      request<TicketPage>(
        `${teamPath(team.id)}/tickets?${search}&limit=20${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`,
        { signal },
      ),
  });
  const href = (ticket: TicketSummary) => `/teams/${team.id}/tickets/${ticket.id}`;
  if (query.isPending) return <Loading />;
  if (query.error) return <Problem error={query.error} retry={() => void query.refetch()} />;
  if (!query.data.items.length)
    return (
      <Card>
        <EmptyState title="Тикеты не найдены" />
      </Card>
    );
  return (
    <>
      <Card className={s.queueCard}>
        <div className={`${ui.tableWrap} ${s.desktopTable}`}>
          <table className={ui.table}>
            <thead>
              <tr>
                <th>Тикет</th>
                <th>Статус</th>
                <th>Приоритет</th>
                <th>Исполнитель</th>
                <th>Первая передача</th>
              </tr>
            </thead>
            <tbody>
              {query.data.items.map((ticket) => (
                <tr key={ticket.id}>
                  <td className={s.ticketTitle}>
                    <span className={s.number}>BUG-{ticket.number}</span>
                    <Link href={href(ticket)}>{ticket.title}</Link>
                    {ticket.overdue && <div className={s.overdue}>Срок истёк</div>}
                  </td>
                  <td>
                    <Badge value={ticket.status} />
                  </td>
                  <td>
                    <Badge value={ticket.priority} />
                  </td>
                  <td>{memberName(members.data, ticket.assignee_id)}</td>
                  <td>{dateTime(ticket.first_submitted_at, team.time_zone)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className={s.mobileCards}>
          {query.data.items.map((ticket) => (
            <article className={s.mobileCard} key={ticket.id}>
              <span className={s.number}>BUG-{ticket.number}</span>
              <Link href={href(ticket)}>{ticket.title}</Link>
              <div className={ui.actions}>
                <Badge value={ticket.status} />
                <Badge value={ticket.priority} />
                {ticket.overdue && <span className={s.overdue}>Срок истёк</span>}
              </div>
              <p>{memberName(members.data, ticket.assignee_id)}</p>
              <p>Первая передача: {dateTime(ticket.first_submitted_at, team.time_zone)}</p>
            </article>
          ))}
        </div>
      </Card>
      <div className={ui.pagination}>
        <span>Страница {cursors.length + 1}</span>
        <div className={ui.actions}>
          <Button
            variant="ghost"
            disabled={!cursors.length}
            onClick={() => setCursors(cursors.slice(0, -1))}
          >
            Назад
          </Button>
          <Button
            variant="ghost"
            disabled={!query.data.next_cursor}
            onClick={() => setCursors([...cursors, query.data.next_cursor!])}
          >
            Далее
          </Button>
        </div>
      </div>
    </>
  );
}

export function TicketQueue() {
  const team = useTeam();
  const { profile } = useSession();
  const members = useMembers();
  const projects = useProjects();
  const params = useSearchParams();
  const search = params.toString();
  const { navigate } = useNavigation();
  const canCreate = team.roles.includes("TESTER") && !team.archived;
  return (
    <>
      <PageHeader
        title="Очередь тикетов"
        actions={
          canCreate && (
            <ActionLink
              href={`/teams/${team.id}/tickets/new${params.get("project_id") ? `?project_id=${params.get("project_id")}` : ""}`}
            >
              <Plus size={16} />
              Создать тикет
            </ActionLink>
          )
        }
      />
      {team.archived && <Alert info>Команда в архиве. Тикеты доступны для чтения.</Alert>}
      <form
        key={`filters:${search}`}
        onSubmit={(event) => {
          event.preventDefault();
          const data = new FormData(event.currentTarget);
          const next = new URLSearchParams();
          for (const [key, value] of data) {
            if (typeof value !== "string" || !value) continue;
            if (key === "deadline_from" || key === "deadline_to") {
              const utc = toUTC(
                value + (key === "deadline_from" ? "T00:00" : "T23:59:59"),
                team.time_zone,
              );
              if (utc) next.set(key, utc);
            } else next.set(key, value);
          }
          navigate(`/teams/${team.id}/tickets?${next}`);
        }}
      >
        <div className={s.toolbar}>
          <input
            className={`${ui.input} ${s.search}`}
            aria-label="Поиск тикетов"
            name="text"
            placeholder="Поиск по названию и описанию…"
            defaultValue={params.get("text") ?? ""}
          />
          <Button type="submit" variant="secondary">
            Применить фильтры
          </Button>
          <ActionLink href={`/teams/${team.id}/tickets`} variant="ghost">
            Сбросить
          </ActionLink>
        </div>
        <div className={s.filters}>
          <Field label="Проект">
            <select
              key={projects.data?.length ?? 0}
              name="project_id"
              defaultValue={params.get("project_id") ?? ""}
            >
              <option value="">Все проекты</option>
              {projects.data?.map((project) => (
                <option key={project.id} value={project.id}>
                  {project.name}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Статус">
            <select name="status" defaultValue={params.get("status") ?? ""}>
              <option value="">Все статусы</option>
              {Object.entries(statuses).map(([key, value]) => (
                <option key={key} value={key}>
                  {value}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Приоритет">
            <select name="priority" defaultValue={params.get("priority") ?? ""}>
              <option value="">Все приоритеты</option>
              {Object.entries(priorities).map(([key, value]) => (
                <option key={key} value={key}>
                  {value}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Исполнитель">
            <select name="assignee_id" defaultValue={params.get("assignee_id") ?? ""}>
              <option value="">Любой исполнитель</option>
              <option value="unassigned">Не назначен</option>
              {members.data?.items
                .filter((m) => m.active)
                .map((member) => (
                  <option key={member.user_id} value={member.user_id}>
                    {member.name}
                    {member.user_id === profile?.id ? " (я)" : ""}
                  </option>
                ))}
            </select>
          </Field>
          <Field label="Срок с">
            <input
              type="date"
              name="deadline_from"
              defaultValue={
                params.get("deadline_from")
                  ? new Intl.DateTimeFormat("en-CA", { timeZone: team.time_zone }).format(
                      new Date(params.get("deadline_from")!),
                    )
                  : ""
              }
            />
          </Field>
          <Field label="Срок по">
            <input
              type="date"
              name="deadline_to"
              defaultValue={
                params.get("deadline_to")
                  ? new Intl.DateTimeFormat("en-CA", { timeZone: team.time_zone }).format(
                      new Date(params.get("deadline_to")!),
                    )
                  : ""
              }
            />
          </Field>
        </div>
        <div className={s.filterBottom}>
          <label className={ui.checkbox}>
            <input
              type="checkbox"
              name="mine"
              value="true"
              defaultChecked={params.get("mine") === "true"}
            />
            Назначенные мне
          </label>
          <label className={ui.checkbox}>
            <input
              type="checkbox"
              name="overdue"
              value="true"
              defaultChecked={params.get("overdue") === "true"}
            />
            Только просроченные
          </label>
        </div>
      </form>
      <Results key={`results:${search}`} search={search} />
    </>
  );
}
