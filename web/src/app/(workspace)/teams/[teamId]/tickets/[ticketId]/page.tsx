import { Suspense } from "react";
import { TicketDetail } from "@/features/tickets/detail";
import { Loading } from "@/shared/ui";

export default async function Page({ params }: { params: Promise<{ ticketId: string }> }) {
  const { ticketId } = await params;
  return (
    <Suspense fallback={<Loading />}>
      <TicketDetail ticketId={ticketId} />
    </Suspense>
  );
}
