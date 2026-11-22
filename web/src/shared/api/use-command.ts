"use client";

import { useRef } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ApiError } from "./client";

export function useCommand<T, V>(
  execute: (variables: V, key: string) => Promise<T>,
  onSuccess?: (result: T, variables: V) => void | Promise<void>,
  scope?: unknown,
) {
  const cache = useQueryClient();
  const attempt = useRef<{ fingerprint: string; key: string } | null>(null);

  return useMutation({
    mutationFn: async (variables: V) => {
      const fingerprint = JSON.stringify({ variables, scope });
      if (!attempt.current || attempt.current.fingerprint !== fingerprint) {
        attempt.current = { fingerprint, key: crypto.randomUUID() };
      }
      try {
        const result = await execute(variables, attempt.current.key);
        attempt.current = null;
        return result;
      } catch (error) {
        if (error instanceof ApiError && error.status >= 400 && error.status < 500)
          attempt.current = null;
        throw error;
      }
    },
    onSuccess,
    onError: async (error) => {
      if (error instanceof ApiError && error.status === 409) await cache.invalidateQueries();
    },
    retry: false,
  });
}
