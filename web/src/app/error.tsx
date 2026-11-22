"use client";

import { Problem } from "@/shared/ui";

export default function ErrorPage({ error, reset }: { error: Error; reset: () => void }) {
  return (
    <main style={{ padding: 32 }}>
      <Problem error={error} retry={reset} />
    </main>
  );
}
