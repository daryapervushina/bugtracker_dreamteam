"use client";

import { useRef } from "react";
import { LoaderCircle, Paperclip } from "lucide-react";
import s from "./file-picker.module.css";

export function FilePicker({
  disabled,
  loading,
  disabledReason,
  onSelect,
}: {
  disabled: boolean;
  loading: boolean;
  disabledReason?: string;
  onSelect: (files: FileList | null) => Promise<void>;
}) {
  const input = useRef<HTMLInputElement>(null);

  return (
    <div className={s.picker}>
      <input
        ref={input}
        type="file"
        hidden
        multiple
        aria-label="Прикрепить файлы"
        accept=".png,.jpg,.jpeg,.webp,.txt,.log,.json,.csv"
        disabled={disabled || loading}
        onChange={async (event) => {
          const current = event.currentTarget;
          try {
            await onSelect(current.files);
          } finally {
            current.value = "";
          }
        }}
      />
      <button
        type="button"
        className={s.button}
        disabled={disabled || loading}
        aria-busy={loading}
        onClick={() => input.current?.click()}
      >
        <span className={s.icon} aria-hidden="true">
          {loading ? <LoaderCircle size={20} className={s.spinner} /> : <Paperclip size={20} />}
        </span>
        <span aria-live="polite">{loading ? "Загрузка…" : "Прикрепить файлы"}</span>
      </button>
      {disabledReason && <span className={s.hint}>{disabledReason}</span>}
    </div>
  );
}
