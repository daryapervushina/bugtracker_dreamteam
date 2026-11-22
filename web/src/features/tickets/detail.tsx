"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { request, teamPath } from "@/shared/api/client";
import type { Ticket } from "@/shared/api/types";
import { dateTime } from "@/shared/lib/dates";
import {
  ActionLink,
  Alert,
  Badge,
  Button,
  Card,
  Loading,
  PageHeader,
  Problem,
  ui,
} from "@/shared/ui";
import { useMembers, useTeam, memberName } from "@/features/teams/context";
import { useProjects } from "@/features/projects/queries";
import { FileList } from "./files";
import { Activity, AttemptView } from "./activity";
import { actionLabels, TicketAction } from "./actions";
import s from "./tickets.module.css";

export function TicketDetail({ ticketId }: { ticketId: string }) {
  const team = useTeam();
  const members = useMembers();
  const projects = useProjects();
  const query = useQuery({
    queryKey: ["team", team.id, "tickets", ticketId],
    queryFn: ({ signal }) =>
      request<Ticket>(`${teamPath(team.id)}/tickets/${ticketId}`, { signal }),
  });
  const [action, setAction] = useState<{ ticket: Ticket; kind: string } | null>(null);
  const [tab, setTab] = useState<"history" | "attempts" | "cycles" | "attachments">("history");
  if (query.isPending) return <Loading />;
  if (query.error) return <Problem error={query.error} retry={() => void query.refetch()} />;
  const ticket = query.data;
  const tabs = {
    history: "История изменений",
    attempts: "Передачи и проверки",
    cycles: "Циклы и релизы",
    attachments: "Все вложения",
  } as const;
  return (
    <>
      <div className={s.head}>
        <span className={s.number}>BUG-{ticket.number}</span>
        <Badge value={ticket.status} />
        <Badge value={ticket.priority} />
        {ticket.overdue && <span className={s.overdue}>Плановый срок истёк</span>}
      </div>
      <PageHeader
        title={ticket.title}
        actions={
          <ActionLink href={`/teams/${team.id}/tickets`} variant="ghost">
            К очереди
          </ActionLink>
        }
      />
      <div className={ui.stack}>
        {team.archived && <Alert info>Команда в архиве. Изменение тикета недоступно.</Alert>}
        <div className={s.layout}>
          <div className={s.body}>
            <Card>
              <div className={ui.stack}>
                <section className={s.section}>
                  <h2>Описание проблемы</h2>
                  <p>{ticket.description}</p>
                </section>
                <section className={s.section}>
                  <h2>Шаги воспроизведения</h2>
                  <ol className={s.steps}>
                    {ticket.steps.map((step, index) => (
                      <li key={index}>{step}</li>
                    ))}
                  </ol>
                </section>
                <div className={ui.formGrid}>
                  <section className={s.section}>
                    <h2>Ожидаемый результат</h2>
                    <p>{ticket.expected_result}</p>
                  </section>
                  <section className={s.section}>
                    <h2>Фактический результат</h2>
                    <p>{ticket.actual_result}</p>
                  </section>
                </div>
                <section className={s.section}>
                  <h2>Вложения</h2>
                  {ticket.attachments.length ? (
                    <FileList files={ticket.attachments} teamId={team.id} ticketId={ticket.id} />
                  ) : (
                    <p className={ui.muted}>Вложений нет</p>
                  )}
                </section>
                <div className={ui.actions}>
                  {ticket.available_actions.includes("edit") && (
                    <ActionLink
                      href={`/teams/${team.id}/tickets/${ticket.id}/edit`}
                      variant="ghost"
                    >
                      Редактировать
                    </ActionLink>
                  )}
                  {ticket.available_actions
                    .filter((value) => value !== "edit")
                    .map((kind) => (
                      <Button
                        key={kind}
                        variant={
                          ["start", "submit", "review"].includes(kind) ? "primary" : "secondary"
                        }
                        onClick={() => setAction({ ticket, kind })}
                      >
                        {actionLabels[kind] ?? kind}
                      </Button>
                    ))}
                </div>
              </div>
            </Card>
            {ticket.latest_attempt && (
              <Card>
                <h2>Последняя передача</h2>
                <div className={s.timeline}>
                  <AttemptView attempt={ticket.latest_attempt} />
                </div>
              </Card>
            )}
          </div>
          <aside>
            <Card>
              <h2>Информация</h2>
              <dl className={s.meta}>
                {[
                  [
                    "Проект",
                    projects.data?.find((p) => p.id === ticket.project_id)?.name ?? "Загрузка…",
                  ],
                  ["Автор", memberName(members.data, ticket.author_id)],
                  ["Исполнитель", memberName(members.data, ticket.assignee_id)],
                  ["Проверяющий", memberName(members.data, ticket.reviewer_id)],
                  ["Плановый срок", dateTime(ticket.deadline, team.time_zone)],
                  ["Обоснование плана", ticket.planning_reason || "Не указано"],
                  ["Цикл", `№${ticket.current_cycle.number}`],
                  [
                    "Первая передача",
                    dateTime(ticket.current_cycle.first_submitted_at, team.time_zone),
                  ],
                  ["Создан", dateTime(ticket.created_at, team.time_zone)],
                  ["Обновлён", dateTime(ticket.updated_at, team.time_zone)],
                ].map(([label, value]) => (
                  <div key={label}>
                    <dt>{label}</dt>
                    <dd>{value}</dd>
                  </div>
                ))}
              </dl>
            </Card>
          </aside>
        </div>
        <div className={s.tabs} role="tablist" aria-label="История работы">
          {Object.entries(tabs).map(([key, label]) => (
            <button
              role="tab"
              aria-selected={tab === key}
              aria-controls="ticket-activity"
              key={key}
              onClick={() => setTab(key as typeof tab)}
            >
              {label}
            </button>
          ))}
        </div>
        <div id="ticket-activity" role="tabpanel" aria-label={tabs[tab]}>
          <Activity ticketId={ticketId} kind={tab} />
        </div>
      </div>
      {action && (
        <TicketAction ticket={action.ticket} action={action.kind} close={() => setAction(null)} />
      )}
    </>
  );
}
