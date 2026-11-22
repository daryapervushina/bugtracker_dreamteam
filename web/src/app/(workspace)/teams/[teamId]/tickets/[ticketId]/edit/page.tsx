import { Suspense } from "react";
import { TicketForm } from "@/features/tickets/form";
import { Loading } from "@/shared/ui";

export default async function Page({ params }: { params: Promise<{ ticketId: string }> }) {
  const { ticketId } = await params;
  return (
    <Suspense fallback={<Loading />}>
      <TicketForm ticketId={ticketId} />
    </Suspense>
  );
}
