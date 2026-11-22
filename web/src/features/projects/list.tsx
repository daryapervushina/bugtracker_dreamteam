"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ExternalLink, FolderKanban, Plus } from "lucide-react";
import { request, teamPath } from "@/shared/api/client";
import type { ProjectPage } from "@/shared/api/types";
import {
  ActionLink,
  Alert,
  Button,
  Card,
  EmptyState,
  Loading,
  PageHeader,
  Problem,
  ui,
} from "@/shared/ui";
import { useTeam } from "@/features/teams/context";
import s from "./projects.module.css";

export function ProjectList() {
  const team = useTeam();
  const [cursors, setCursors] = useState<string[]>([]);
  const cursor = cursors.at(-1);
  const query = useQuery({
    queryKey: ["team", team.id, "projects", cursor ?? "first"],
    queryFn: ({ signal }) =>
      request<ProjectPage>(
        `${teamPath(team.id)}/projects?limit=12${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`,
        { signal },
      ),
  });
  const base = `/teams/${team.id}`;
  return (
    <>
      <PageHeader
        title="Проекты"
        actions={
          !team.archived && (
            <ActionLink href={`${base}/projects/new`}>
              <Plus size={16} />
              Создать проект
            </ActionLink>
          )
        }
      />
      {team.archived && <Alert info>Команда в архиве. Проекты доступны для чтения.</Alert>}
      {query.isPending ? (
        <Loading />
      ) : query.error ? (
        <Problem error={query.error} retry={() => void query.refetch()} />
      ) : (
        <>
          {!query.data.items.length ? (
            <Card>
              <EmptyState title="Пока нет проектов" />
            </Card>
          ) : (
            <div className={s.list}>
              {query.data.items.map((project) => (
                <Card key={project.id}>
                  <div className={s.project}>
                    <span className={s.icon}>
                      <FolderKanban size={23} />
                    </span>
                    <div className={s.details}>
                      <h2>{project.name}</h2>
                      <p>{project.description}</p>
                      <div className={s.repositories}>
                        {project.repositories.map((repository) => (
                          <a
                            key={repository.url}
                            href={repository.url}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            <ExternalLink size={13} />
                            {repository.name}
                          </a>
                        ))}
                      </div>
                    </div>
                    <div className={ui.actions}>
                      {!team.archived && (
                        <ActionLink href={`${base}/projects/${project.id}/edit`} variant="ghost">
                          Редактировать
                        </ActionLink>
                      )}
                      <ActionLink
                        href={`${base}/tickets?project_id=${project.id}`}
                        variant="secondary"
                      >
                        Открыть проект
                      </ActionLink>
                    </div>
                  </div>
                </Card>
              ))}
            </div>
          )}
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
      )}
    </>
  );
}
