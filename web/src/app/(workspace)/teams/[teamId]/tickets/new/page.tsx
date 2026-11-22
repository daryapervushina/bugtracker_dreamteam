import { Suspense } from "react";
import { TicketForm } from "@/features/tickets/form";
import { Loading } from "@/shared/ui";

export default function Page() {
  return (
    <Suspense fallback={<Loading />}>
      <TicketForm />
    </Suspense>
  );
}
