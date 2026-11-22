"use client";

import { useState } from "react";
import { Download, FileText, X } from "lucide-react";
import { apiResponse, teamPath } from "@/shared/api/client";
import type { Attachment } from "@/shared/api/types";
import { ErrorMessage } from "@/shared/ui";
import s from "./tickets.module.css";

export function FileList({
  files,
  teamId,
  ticketId,
  remove,
  draftIds = [],
}: {
  files: Attachment[];
  teamId: string;
  ticketId?: string;
  remove?: (id: string) => void;
  draftIds?: string[];
}) {
  const [error, setError] = useState<unknown>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const download = async (file: Attachment) => {
    setBusy(file.id);
    setError(null);
    try {
      const response = await apiResponse(
        `${teamPath(teamId)}/tickets/${ticketId}/attachments/${file.id}`,
      );
      const blob = await response.blob();
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = url;
      anchor.download = file.file_name;
      document.body.append(anchor);
      anchor.click();
      anchor.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (e) {
      setError(e);
    } finally {
      setBusy(null);
    }
  };
  return (
    <>
      <ErrorMessage error={error} />
      <div className={s.files}>
        {files.map((file) => (
          <div className={s.file} key={file.id}>
            <FileText size={18} />
            <span>
              {file.file_name}
              <br />
              <small>
                {(file.size / 1024).toFixed(1)} КБ
                {!file.active && !draftIds.includes(file.id) && ticketId
                  ? " · Удалён из описания"
                  : ""}
              </small>
            </span>
            {ticketId && !draftIds.includes(file.id) && (
              <button
                type="button"
                disabled={!!busy}
                aria-label={`Скачать ${file.file_name}`}
                onClick={() => void download(file)}
              >
                <Download size={16} />
              </button>
            )}
            {remove && (
              <button
                type="button"
                aria-label={`Убрать ${file.file_name}`}
                onClick={() => remove(file.id)}
              >
                <X size={15} />
              </button>
            )}
          </div>
        ))}
      </div>
    </>
  );
}
