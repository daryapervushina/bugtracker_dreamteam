import { ActionLink, EmptyState } from "@/shared/ui";

export default function NotFound() {
  return (
    <EmptyState
      title="Страница не найдена"
      action={<ActionLink href="/teams">К командам</ActionLink>}
    />
  );
}
