"use client";

import { useQuery } from "@tanstack/react-query";
import { request, teamPath } from "@/shared/api/client";
import type { ProjectPage } from "@/shared/api/types";
import { useTeam } from "@/features/teams/context";

export function useProjects() {
  const team = useTeam();
  return useQuery({
    queryKey: ["team", team.id, "projects", "all"],
    queryFn: async ({ signal }) => {
      const items: ProjectPage["items"] = [];
      let cursor: string | undefined;
      do {
        const page = await request<ProjectPage>(
          `${teamPath(team.id)}/projects?limit=100${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`,
          { signal },
        );
        items.push(...page.items);
        cursor = page.next_cursor;
      } while (cursor);
      return items;
    },
  });
}
