"use client";

import * as Dropdown from "@radix-ui/react-dropdown-menu";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Bell,
  Bug,
  Check,
  ChevronDown,
  ChevronsUpDown,
  FolderKanban,
  LayoutList,
  LogOut,
  Menu,
  Plus,
  Settings,
  Users,
  UserRound,
} from "lucide-react";
import Link from "next/link";
import { useParams, usePathname, useRouter } from "next/navigation";
import { useEffect, useState, type ReactNode } from "react";
import { request, teamPath } from "@/shared/api/client";
import { listenNotifications } from "@/shared/api/stream";
import type { NotificationPage, Team } from "@/shared/api/types";
import { useSession } from "@/shared/auth/session";
import { TeamContext } from "@/features/teams/context";
import { roles } from "@/shared/lib/labels";
import { ErrorMessage, Loading, Problem } from ".";
import { useNavigation } from "./unsaved";
import s from "./shell.module.css";

export function WorkspaceShell({ children }: { children: ReactNode }) {
  const { profile, ready, logoutRedirect, signOut, reload } = useSession();
  const params = useParams<{ teamId?: string }>();
  const teamId = params.teamId;
  const pathname = usePathname();
  const router = useRouter();
  const { navigate, discard } = useNavigation();
  const [mobileOpen, setMobileOpen] = useState(false);
  const cache = useQueryClient();
  const [logoutError, setLogoutError] = useState<unknown>(null);
  const teamQuery = useQuery({
    queryKey: ["team", teamId, "details"],
    queryFn: ({ signal }) => request<Team>(teamPath(teamId!), { signal }),
    enabled: !!teamId && !!profile,
  });
  const team = teamQuery.data ?? null;
  const notifications = useQuery({
    queryKey: ["team", teamId, "notifications", "count"],
    queryFn: ({ signal }) =>
      request<NotificationPage>(`${teamPath(teamId!)}/notifications?limit=1`, { signal }),
    enabled: !!team && !!profile,
  });

  useEffect(() => {
    if (ready && !profile)
      router.replace(logoutRedirect ?? `/login?next=${encodeURIComponent(pathname)}`);
  }, [ready, profile, logoutRedirect, pathname, router]);

  useEffect(() => {
    if (!teamId || !team?.id || !profile?.id) return;
    const controller = new AbortController();
    void listenNotifications(
      teamId,
      controller.signal,
      () => {
        void cache.invalidateQueries({ queryKey: ["team", teamId] });
      },
      () => {
        void cache.cancelQueries({ queryKey: ["team", teamId] });
        cache.removeQueries({ queryKey: ["team", teamId] });
        void reload();
        router.replace("/teams");
      },
    );
    return () => controller.abort();
  }, [teamId, team?.id, profile?.id, cache, reload, router]);

  if (!ready || !profile) return <Loading text="Проверяем сеанс…" />;

  const current = pathname.includes("/notifications")
    ? "Уведомления"
    : pathname.includes("/settings")
      ? "Настройки команды"
      : pathname.includes("/tickets")
        ? "Тикеты"
        : pathname.includes("/projects")
          ? "Проекты"
          : pathname === "/account"
            ? "Мой профиль"
            : "Команды";
  const base = teamId ? `/teams/${teamId}` : "";
  const go = (path: string) => {
    setMobileOpen(false);
    navigate(path);
  };

  return (
    <div className={s.shell}>
      <a href="#main-content" className={s.skip}>
        Перейти к содержимому
      </a>
      {mobileOpen && (
        <button
          className={s.backdrop}
          onClick={() => setMobileOpen(false)}
          aria-label="Закрыть навигацию"
        />
      )}
      <aside className={s.sidebar} data-open={mobileOpen}>
        <Link href="/teams" className={s.brand}>
          <span className={s.brandIcon}>
            <Bug size={18} />
          </span>
          BUG TRACKER
        </Link>
        <Dropdown.Root>
          <Dropdown.Trigger asChild>
            <button className={s.teamButton} aria-label="Выбрать команду">
              <span>{team?.name ?? "Мои команды"}</span>
              <ChevronDown size={14} />
            </button>
          </Dropdown.Trigger>
          <Dropdown.Portal>
            <Dropdown.Content className={s.menu} sideOffset={6} align="start">
              <Dropdown.Label className={s.menuLabel}>ВАШИ КОМАНДЫ</Dropdown.Label>
              {profile.teams.map((item) => (
                <Dropdown.Item
                  className={s.menuItem}
                  key={item.id}
                  onSelect={() => go(`/teams/${item.id}/projects`)}
                >
                  <Users size={14} />
                  <span>
                    {item.name}
                    {item.archived ? " · Архив" : ""}
                  </span>
                  {item.id === teamId && <Check size={14} />}
                </Dropdown.Item>
              ))}
              <Dropdown.Separator className={s.menuSeparator} />
              <Dropdown.Item className={s.menuItem} onSelect={() => go("/teams/new")}>
                <Plus size={14} />
                Создать команду
              </Dropdown.Item>
              <Dropdown.Item className={s.menuItem} onSelect={() => go("/teams")}>
                <Users size={14} />
                Все команды
              </Dropdown.Item>
            </Dropdown.Content>
          </Dropdown.Portal>
        </Dropdown.Root>
        <nav className={s.nav} aria-label="Основная навигация">
          {teamId ? (
            <>
              <Link
                href={`${base}/projects`}
                data-active={current === "Проекты"}
                onClick={() => setMobileOpen(false)}
              >
                <FolderKanban size={17} />
                Проекты
              </Link>
              <Link
                href={`${base}/tickets`}
                data-active={current === "Тикеты"}
                onClick={() => setMobileOpen(false)}
              >
                <LayoutList size={17} />
                Тикеты
              </Link>
              <Link
                href={`${base}/notifications`}
                data-active={current === "Уведомления"}
                onClick={() => setMobileOpen(false)}
              >
                <Bell size={17} />
                Уведомления
                {(notifications.data?.unread_count ?? 0) > 0 && (
                  <span className={s.count}>{notifications.data!.unread_count}</span>
                )}
              </Link>
              <Link
                href={`${base}/settings`}
                data-active={current === "Настройки команды"}
                onClick={() => setMobileOpen(false)}
              >
                <Settings size={17} />
                Команда
              </Link>
            </>
          ) : (
            <Link href="/teams" data-active={pathname.startsWith("/teams")}>
              <Users size={17} />
              Мои команды
            </Link>
          )}
        </nav>
        <div className={s.account}>
          <Dropdown.Root>
            <Dropdown.Trigger asChild>
              <button className={s.accountButton} aria-label="Меню аккаунта">
                <span className={s.avatar}>
                  {profile.name
                    .split(" ")
                    .map((v) => v[0])
                    .slice(0, 2)
                    .join("")
                    .toUpperCase()}
                </span>
                <span className={s.accountInfo}>
                  <strong>{profile.name}</strong>
                  {!!team?.roles.length && (
                    <small>{team.roles.map((role) => roles[role]).join(" · ")}</small>
                  )}
                </span>
                <ChevronsUpDown size={13} />
              </button>
            </Dropdown.Trigger>
            <Dropdown.Portal>
              <Dropdown.Content className={s.menu} side="top" align="start" sideOffset={12}>
                <Dropdown.Item className={s.menuItem} onSelect={() => go("/account")}>
                  <UserRound size={14} />
                  Мой профиль
                </Dropdown.Item>
                <Dropdown.Separator className={s.menuSeparator} />
                <Dropdown.Item
                  className={s.menuItem}
                  onSelect={() =>
                    discard(() => {
                      void signOut().catch(setLogoutError);
                    })
                  }
                >
                  <LogOut size={14} />
                  Выйти из аккаунта
                </Dropdown.Item>
              </Dropdown.Content>
            </Dropdown.Portal>
          </Dropdown.Root>
        </div>
      </aside>
      <div className={s.main}>
        <div className={s.topbar}>
          <button
            className={s.mobileButton}
            onClick={() => setMobileOpen(!mobileOpen)}
            aria-label="Открыть навигацию"
          >
            <Menu size={21} />
          </button>
          <Link href="/teams">Команды</Link>
          {team && (
            <>
              <span>/</span>
              <span>{team.name}</span>
            </>
          )}
          <span>/</span>
          <span>{current}</span>
        </div>
        <main id="main-content" className={s.content}>
          <ErrorMessage error={logoutError} />
          {teamId && teamQuery.isPending ? (
            <Loading />
          ) : teamId && teamQuery.error ? (
            <Problem error={teamQuery.error} retry={() => void teamQuery.refetch()} />
          ) : (
            <TeamContext.Provider value={team}>{children}</TeamContext.Provider>
          )}
        </main>
      </div>
    </div>
  );
}
