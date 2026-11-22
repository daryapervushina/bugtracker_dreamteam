import { apiResponse, ApiError, refreshAccess, request, teamPath } from "./client";
import type { NotificationPage } from "./types";

export async function listenNotifications(
  teamId: string,
  signal: AbortSignal,
  onChange: () => void,
  onAccessLost: () => void,
) {
  let cursor = 0;
  let initialized = false;
  let delay = 1000;

  while (!signal.aborted) {
    try {
      if (!initialized) {
        const page = await request<NotificationPage>(`${teamPath(teamId)}/notifications?limit=1`, {
          signal,
        });
        cursor = page.stream_cursor;
        initialized = true;
        onChange();
      }
      const response = await apiResponse(`${teamPath(teamId)}/notifications/stream`, {
        signal,
        headers: { "Last-Event-ID": String(cursor) },
      });
      if (!response.body) throw new Error("Empty notification stream");
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = "";
      delay = 1000;
      try {
        while (!signal.aborted) {
          const { done, value } = await reader.read();
          if (done) break;
          buffer += decoder.decode(value, { stream: true });
          buffer = buffer.replace(/\r\n/g, "\n");
          let boundary: number;
          while ((boundary = buffer.indexOf("\n\n")) >= 0) {
            const frame = buffer.slice(0, boundary);
            buffer = buffer.slice(boundary + 2);
            const lines = frame.split("\n");
            const event = lines
              .find((line) => line.startsWith("event:"))
              ?.slice(6)
              .trim();
            const id = Number(
              lines
                .find((line) => line.startsWith("id:"))
                ?.slice(3)
                .trim() ?? 0,
            );
            const data = lines
              .filter((line) => line.startsWith("data:"))
              .map((line) => line.slice(5).trimStart())
              .join("\n");
            if (event === "notification.created" && id > cursor) {
              cursor = id;
              onChange();
            }
            if (event === "access_lost") {
              const reason = JSON.parse(data) as { code: string };
              if (reason.code === "not_found") {
                onAccessLost();
                return;
              }
              await refreshAccess(true);
              throw new Error("Reconnect notification stream");
            }
          }
        }
      } finally {
        await reader.cancel().catch(() => {});
        reader.releaseLock();
      }
    } catch (error) {
      if (signal.aborted) return;
      if (error instanceof ApiError && (error.status === 403 || error.status === 404)) {
        onAccessLost();
        return;
      }
      if (error instanceof ApiError && error.status === 401) return;
    }
    await new Promise<void>((resolve) => {
      const complete = () => {
        clearTimeout(timer);
        signal.removeEventListener("abort", complete);
        resolve();
      };
      const timer = setTimeout(complete, delay);
      signal.addEventListener("abort", complete, { once: true });
    });
    delay = Math.min(delay * 2, 15000);
  }
}
