"use client";

import { useForm } from "react-hook-form";
import { useMutation } from "@tanstack/react-query";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useRouter } from "next/navigation";
import { ApiError, clearAuth, request } from "@/shared/api/client";
import { useSession } from "@/shared/auth/session";
import { serverErrors } from "@/shared/lib/forms";
import { Alert, Button, Card, ErrorMessage, Field, PageHeader, ui } from "@/shared/ui";
import { useUnsavedChanges } from "@/shared/ui/unsaved";

const schema = z
  .object({
    current_password: z.string().min(1, "Введите текущий пароль"),
    new_password: z.string().min(12, "Минимум 12 символов").max(128, "Максимум 128 символов"),
    confirmation: z.string(),
  })
  .refine((values) => values.new_password === values.confirmation, {
    path: ["confirmation"],
    message: "Пароли не совпадают",
  });
type Values = z.infer<typeof schema>;
export function AccountProfile() {
  const { profile } = useSession();
  const router = useRouter();
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { current_password: "", new_password: "", confirmation: "" },
  });
  useUnsavedChanges(form.formState.isDirty);
  const command = useMutation({
    mutationFn: (values: Values) =>
      request("/me/password", {
        method: "POST",
        body: { current_password: values.current_password, new_password: values.new_password },
      }),
    onSuccess: () => {
      form.reset();
      clearAuth("/login?password_changed=true");
      router.replace("/login?password_changed=true");
    },
    retry: false,
  });

  const currentPasswordError =
    command.error instanceof ApiError &&
    command.error.code === "validation_failed" &&
    Boolean(command.error.fields.current_password);

  return (
    <>
      <PageHeader title="Мой профиль" />
      <div className={ui.stack} style={{ maxWidth: 760 }}>
        <Card>
          <h2>Личные данные</h2>
          <div className={ui.formGrid}>
            <Field label="Имя">
              <input readOnly value={profile?.name ?? ""} />
            </Field>
            <Field label="Электронная почта">
              <input readOnly value={profile?.email ?? ""} />
            </Field>
          </div>
        </Card>
        <Card>
          <form
            className={ui.form}
            onSubmit={form.handleSubmit(async (values) => {
              try {
                await command.mutateAsync(values);
              } catch (error) {
                serverErrors(error, form.setError);
              }
            })}
            noValidate
          >
            <h2>Изменение пароля</h2>
            <Alert info>Все сеансы будут завершены.</Alert>
            {!currentPasswordError && <ErrorMessage error={command.error} />}
            <Field label="Текущий пароль" error={form.formState.errors.current_password?.message || (currentPasswordError ? "Неверный текущий пароль" : undefined)}>
              <input
                type="password"
                autoComplete="current-password"
                {...form.register("current_password")}
              />
            </Field>
            <Field label="Новый пароль" error={form.formState.errors.new_password?.message}>
              <input
                type="password"
                autoComplete="new-password"
                {...form.register("new_password")}
              />
            </Field>
            <Field
              label="Подтвердите новый пароль"
              error={form.formState.errors.confirmation?.message}
            >
              <input
                type="password"
                autoComplete="new-password"
                {...form.register("confirmation")}
              />
            </Field>
            <div>
              <Button type="submit" loading={command.isPending}>
                Сменить пароль
              </Button>
            </div>
          </form>
        </Card>
      </div>
    </>
  );
}
