"use client";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { ApiError } from "@/shared/api/client";
import { SessionProvider } from "@/shared/auth/session";
import { UnsavedProvider } from "@/shared/ui/unsaved";

export function Providers({ children }: { children: ReactNode }) {
  const [client] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 15000,
            retry: (attempt, error) =>
              !(error instanceof ApiError && error.status >= 400 && error.status < 500) &&
              attempt < 2,
          },
          mutations: { retry: false },
        },
      }),
  );
  return (
    <QueryClientProvider client={client}>
      <SessionProvider>
        <UnsavedProvider>{children}</UnsavedProvider>
      </SessionProvider>
    </QueryClientProvider>
  );
}
