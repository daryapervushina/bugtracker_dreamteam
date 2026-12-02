"use client";

import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { request, teamPath } from "@/shared/api/client";
import type { Attachment, AttemptPage, CyclePage, HistoryPage, Schema } from "@/shared/api/types";
import { dateTime, calendarDate } from "@/shared/lib/dates";
import { eventLabels, timingLabels } from "@/shared/lib/labels";
import { Badge, Button, Card, EmptyState, ErrorMessage, Loading, ui } from "@/shared/ui";
import { memberName, useTeam, useMembers } from "@/features/teams/context";
import { FileList } from "./files";
import s from "./tickets.module.css";

export function AttemptView({ attempt }: { attempt: Schema["Attempt"] }) {
  const team = useTeam();
  const members = useMembers();
  return (
    <>
      <h3>
        Передача №{attempt.number} · {dateTime(attempt.submitted_at, team.time_zone)}
      </h3>
      <p>
        {memberName(members.data, attempt.author_id)} · {timingLabels[attempt.timing]}
      </p>
      <p>Срок на момент передачи: {dateTime(attempt.deadline_snapshot, team.time_zone)}</p>
      {attempt.links.map((link, index) => (
        <p key={index}>
          <a href={link.url} target="_blank" rel="noopener noreferrer">
            {link.kind === "COMMIT" ? "Коммит" : "MR / PR"}: {link.url}
          </a>
        </p>
      ))}
      {attempt.build && <p>Сборка: {attempt.build}</p>}
      {attempt.tag && <p>Тег: {attempt.tag}</p>}
      {attempt.comment && <p>{attempt.comment}</p>}
      {attempt.review && (
        <>
          <Badge
            value={attempt.review.result === "ACCEPTED" ? "CLOSED" : "RETURNED"}
            label={
              attempt.review.result === "ACCEPTED"
                ? "Исправление принято"
                : "Возвращено на доработку"
            }
          />
          <p>
            Проверил: {memberName(members.data, attempt.review.author_id)} ·{" "}
            {dateTime(attempt.review.recorded_at, team.time_zone)}
          </p>
          {attempt.review.reason && <p>Комментарий: {attempt.review.reason}</p>}
        </>
      )}
    </>
  );
}

function ReleaseView({ release }: { release: Schema["Release"] }) {
  const team = useTeam();
  const members = useMembers();
  return (
    <>
      <p>
        <strong>Релиз {release.version}</strong> · {calendarDate(release.published_date)}
      </p>
      {release.url && (
        <p>
          <a href={release.url} target="_blank" rel="noopener noreferrer">
            Открыть релиз
          </a>
        </p>
      )}
      <p>
        Зафиксировал: {memberName(members.data, release.recorded_by)} ·{" "}
        {dateTime(release.recorded_at, team.time_zone)}
      </p>
    </>
  );
}

const fields: Record<string, string> = {
  title: "Название",
  description: "Описание",
  steps: "Шаги",
  expected_result: "Ожидаемый результат",
  actual_result: "Фактический результат",
  priority: "Приоритет",
  deadline: "Плановый срок",
  planning_reason: "Обоснование плана",
  assignee_id: "Исполнитель",
  reviewer_id: "Проверяющий",
  status: "Статус",
  reason: "Причина",
  result: "Результат",
  version: "Версия",
  published_date: "Дата релиза",
  attachment_ids: "Вложения",
  links: "Ссылки",
  comment: "Комментарий",
  build: "Сборка",
  tag: "Тег",
  from: "Было",
  to: "Стало",
  before: "Было",
  after: "Стало",
};
function ChangeValue({ value }: { value: unknown }) {
  if (value === null || value === undefined) return <span>Не указано</span>;
  if (typeof value !== "object") return <span>{String(value)}</span>;
  if (Array.isArray(value))
    return (
      <ul>
        {value.map((item, index) => (
          <li key={index}>
            <ChangeValue value={item} />
          </li>
        ))}
      </ul>
    );
  return (
    <dl>
      {Object.entries(value).map(([key, item]) => (
        <div key={key}>
          <dt>{fields[key] ?? key}</dt>
          <dd>
            <ChangeValue value={item} />
          </dd>
        </div>
      ))}
    </dl>
  );
}

function AttachmentsActivity({ ticketId }: { ticketId: string }) {
  const team = useTeam();
  const files = useQuery({
    queryKey: ["team", team.id, "tickets", ticketId, "attachments"],
    queryFn: ({ signal }) =>
      request<{ items: Attachment[] }>(
        `${teamPath(team.id)}/tickets/${ticketId}/attachments?include_removed=true`,
        { signal },
      ),
  });
  return (
    <Card>
      {files.isPending ? (
        <Loading />
      ) : files.error ? (
        <ErrorMessage error={files.error} />
      ) : files.data.items.length ? (
        <FileList files={files.data.items} teamId={team.id} ticketId={ticketId} />
      ) : (
        <EmptyState title="Вложений нет" />
      )}
    </Card>
  );
}

type TimelineKind = "history" | "attempts" | "cycles";

export function Activity({
  ticketId,
  kind,
}: {
  ticketId: string;
  kind: TimelineKind | "attachments";
}) {
  return kind === "attachments" ? (
    <AttachmentsActivity ticketId={ticketId} />
  ) : (
    <TimelineActivity ticketId={ticketId} kind={kind} />
  );
}

function TimelineActivity({ ticketId, kind }: { ticketId: string; kind: TimelineKind }) {
  const team = useTeam();
  const members = useMembers();
  const query = useInfiniteQuery({
    queryKey: ["team", team.id, "tickets", ticketId, kind],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam, signal }) =>
      request<HistoryPage | AttemptPage | CyclePage>(
        `${teamPath(team.id)}/tickets/${ticketId}/${kind}?limit=15${pageParam ? `&cursor=${pageParam}` : ""}`,
        { signal },
      ),
    getNextPageParam: (page) => page.next_cursor,
  });
  if (query.isPending) return <Loading />;
  if (query.error) return <ErrorMessage error={query.error} />;
  const pages = query.data.pages;
  return (
    <Card>
      {!pages[0].items.length ? (
        <EmptyState title="Записей пока нет" />
      ) : (
        <ul className={s.timeline}>
          {pages
            .flatMap<Schema["HistoryEvent"] | Schema["Attempt"] | Schema["Cycle"]>(
              (page) => page.items,
            )
            .map((item) => (
              <li key={item.id}>
                {kind === "attempts" ? (
                  <AttemptView attempt={item as Schema["Attempt"]} />
                ) : kind === "cycles" ? (
                  <>
                    <h3>
                      Цикл №{(item as Schema["Cycle"]).number}
                      {(item as Schema["Cycle"]).current ? " · Текущий" : ""}
                    </h3>
                    <p>
                      Открыт: {dateTime((item as Schema["Cycle"]).opened_at, team.time_zone)} ·{" "}
                      {memberName(members.data, (item as Schema["Cycle"]).opened_by)}
                    </p>
                    <p>{(item as Schema["Cycle"]).reason}</p>
                    <p>План: {dateTime((item as Schema["Cycle"]).deadline, team.time_zone)}</p>
                    <p>{(item as Schema["Cycle"]).planning_reason}</p>
                    <p>
                      Первая передача:{" "}
                      {dateTime((item as Schema["Cycle"]).first_submitted_at, team.time_zone)}
                    </p>
                    <p>Закрыт: {dateTime((item as Schema["Cycle"]).closed_at, team.time_zone)}</p>
                    {(item as Schema["Cycle"]).release && (
                      <ReleaseView release={(item as Schema["Cycle"]).release!} />
                    )}
                  </>
                ) : (
                  <>
                    <h3>
                      {eventLabels[(item as Schema["HistoryEvent"]).kind] ??
                        (item as Schema["HistoryEvent"]).kind}
                    </h3>
                    <p>
                      {memberName(members.data, (item as Schema["HistoryEvent"]).actor_id)} ·{" "}
                      {dateTime((item as Schema["HistoryEvent"]).recorded_at, team.time_zone)}
                    </p>
                    <details>
                      <summary>Изменения</summary>
                      <ChangeValue value={(item as Schema["HistoryEvent"]).changes} />
                    </details>
                  </>
                )}
              </li>
            ))}
        </ul>
      )}
      {query.hasNextPage && (
        <div className={ui.pagination}>
          <Button
            variant="ghost"
            loading={query.isFetchingNextPage}
            onClick={() => void query.fetchNextPage()}
          >
            Загрузить ещё
          </Button>
        </div>
      )}
    </Card>
  );
}
