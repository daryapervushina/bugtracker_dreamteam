"use client";

import { createContext, useContext } from "react";
import { useQuery } from "@tanstack/react-query";
import { request, teamPath } from "@/shared/api/client";
import type { Members, Team } from "@/shared/api/types";

export const TeamContext = createContext<Team | null>(null);

export function useTeam() {
  const team = useContext(TeamContext);
  if (!team) throw new Error("Team context is missing");
  return team;
}

export function useMembers() {
  const team = useTeam();
  return useQuery({
    queryKey: ["team", team.id, "members"],
    queryFn: ({ signal }) => request<Members>(`${teamPath(team.id)}/members`, { signal }),
  });
}

export function memberName(members: Members | undefined, id: string | null | undefined) {
  if (!id) return "Не назначен";
  return members?.items.find((member) => member.user_id === id)?.name ?? "Участник недоступен";
}
