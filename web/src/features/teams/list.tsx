"use client";

import { Plus, Users } from "lucide-react";
import { useState } from "react";
import { useSession } from "@/shared/auth/session";
import { roles } from "@/shared/lib/labels";
import { ActionLink, Badge, Card, EmptyState, PageHeader, ui } from "@/shared/ui";
import s from "./teams.module.css";

export function TeamList() {
  const { profile } = useSession();
  const [archived, setArchived] = useState(false);
  const teams = profile?.teams.filter((team) => archived || !team.archived) ?? [];

  return (
    <>
      <PageHeader
        title="Мои команды"
        actions={
          <ActionLink href="/teams/new">
            <Plus size={16} />
            Создать команду
          </ActionLink>
        }
      />
      <label className={ui.checkbox} style={{ marginBottom: 23 }}>
        <input
          type="checkbox"
          checked={archived}
          onChange={(event) => setArchived(event.target.checked)}
        />
        Показывать архивные команды
      </label>
      {!teams.length ? (
        <Card>
          <EmptyState title="Команд пока нет" />
        </Card>
      ) : (
        <div className={s.grid}>
          {teams.map((team) => (
            <section className={s.teamCard} key={team.id}>
              <div className={s.teamTop}>
                <span className={s.teamIcon}>
                  <Users size={21} />
                </span>
                <h2>{team.name}</h2>
              </div>
              <div className={s.roles}>
                {team.is_owner && <Badge value="OWNER" label="Владелец" />}
                {team.roles.map((role) => (
                  <Badge key={role} value={role} label={roles[role]} />
                ))}
                {team.archived && <Badge value="ARCHIVED" label="Архив" />}
              </div>
              <ActionLink href={`/teams/${team.id}/projects`} variant="secondary">
                Открыть команду
              </ActionLink>
            </section>
          ))}
        </div>
      )}
    </>
  );
}
