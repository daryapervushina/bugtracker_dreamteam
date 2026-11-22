import { Suspense } from "react";
import { TicketQueue } from "@/features/tickets/queue";
import { Loading } from "@/shared/ui";

export default function Page() {
  return (
    <Suspense fallback={<Loading />}>
      <TicketQueue />
    </Suspense>
  );
}
