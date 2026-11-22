"use client";

import { useState } from "react";
import Link from "next/link";
import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import { Bell, Check } from "lucide-react";
import { request, teamPath } from "@/shared/api/client";
import { useCommand } from "@/shared/api/use-command";
import type { NotificationPage, Schema } from "@/shared/api/types";
import { dateTime } from "@/shared/lib/dates";
import {
  Button,
  Card,
  EmptyState,
  ErrorMessage,
  Loading,
  PageHeader,
  Problem,
  ui,
} from "@/shared/ui";
import { useTeam } from "@/features/teams/context";
import s from "./notifications.module.css";

export function Notifications() {
  const team = useTeam();
  const cache = useQueryClient();
  const [unread, setUnread] = useState(false);
  const query = useInfiniteQuery({
    queryKey: ["team", team.id, "notifications", "list"],
    initialPageParam: undefined as number | undefined,
    queryFn: ({ pageParam, signal }) =>
      request<NotificationPage>(
        `${teamPath(team.id)}/notifications?limit=20${pageParam ? `&cursor=${pageParam}` : ""}`,
        { signal },
      ),
    getNextPageParam: (page) => page.next_cursor,
  });
  const command = useCommand(
    (notification: Schema["Notification"]) =>
      request(`${teamPath(team.id)}/notifications/${notification.id}/read`, { method: "PUT" }),
    async () => {
      await cache.invalidateQueries({ queryKey: ["team", team.id, "notifications"] });
    },
  );
  return (
    <>
      <PageHeader title="Уведомления" />
      <label className={ui.checkbox}>
        <input
          type="checkbox"
          checked={unread}
          onChange={(event) => setUnread(event.target.checked)}
        />
        Только непрочитанные
      </label>
      <div className={s.list}>
        <ErrorMessage error={command.error} />
        {query.isPending ? (
          <Loading />
        ) : query.error ? (
          <Problem error={query.error} retry={() => void query.refetch()} />
        ) : !query.data.pages[0].items.length ? (
          <Card>
            <EmptyState title="Новых уведомлений нет" />
          </Card>
        ) : (
          <>
            {query.data.pages
              .flatMap((page) => page.items)
              .filter((item) => !unread || !item.read_at)
              .map((item) => (
                <Card key={item.id}>
                  <div className={s.item} data-unread={!item.read_at}>
                    <span className={s.icon}>
                      <Bell size={18} />
                    </span>
                    <div className={s.body}>
                      <Link
                        href={`/teams/${team.id}/tickets/${item.ticket_id}`}
                        onClick={() => {
                          if (!item.read_at) command.mutate(item);
                        }}
                      >
                        {item.message}
                      </Link>
                      <p>
                        {dateTime(item.created_at, team.time_zone)}
                        {!item.read_at && <span className={s.dot}> · Новое</span>}
                      </p>
                    </div>
                    {!item.read_at && (
                      <Button
                        variant="ghost"
                        loading={command.isPending && command.variables?.id === item.id}
                        onClick={() => command.mutate(item)}
                      >
                        <Check size={15} />
                        Прочитано
                      </Button>
                    )}
                  </div>
                </Card>
              ))}
            {query.hasNextPage && (
              <Button
                variant="ghost"
                loading={query.isFetchingNextPage}
                onClick={() => void query.fetchNextPage()}
              >
                Загрузить ещё
              </Button>
            )}
          </>
        )}
      </div>
    </>
  );
}
