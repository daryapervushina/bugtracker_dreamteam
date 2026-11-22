"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { Bug } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { request } from "@/shared/api/client";
import type { AuthResult } from "@/shared/api/types";
import { useSession } from "@/shared/auth/session";
import { Alert, Button, ErrorMessage, Field, Loading, ui } from "@/shared/ui";
import { serverErrors } from "@/shared/lib/forms";
import s from "./auth.module.css";

export function AuthScreen({ register = false }: { register?: boolean }) {
  const { profile, ready, signIn } = useSession();
  const router = useRouter();
  const params = useSearchParams();
  const destination = params.get("next");
  const next =
    destination?.startsWith("/") &&
    !destination.startsWith("//") &&
    !/[\\\u0000-\u001f]/.test(destination) &&
    !/^\/(login|register)/.test(destination)
      ? destination
      : "/teams";
  const schema = z
    .object({
      name: z.string(),
      email: z.email("Введите корректную почту").max(254),
      password: z
        .string()
        .min(register ? 12 : 1, register ? "Минимум 12 символов" : "Введите пароль")
        .max(128, "Максимум 128 символов"),
      confirmation: z.string(),
    })
    .superRefine((data, ctx) => {
      if (register && (!data.name.trim() || data.name.trim().length > 200))
        ctx.addIssue({
          code: "custom",
          path: ["name"],
          message: "Введите имя длиной до 200 символов",
        });
      if (register && data.password !== data.confirmation)
        ctx.addIssue({ code: "custom", path: ["confirmation"], message: "Пароли не совпадают" });
    });
  type Input = z.infer<typeof schema>;
  const form = useForm<Input>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", email: "", password: "", confirmation: "" },
  });
  const mutation = useMutation({
    mutationFn: (values: Input) =>
      request<AuthResult>(`/auth/${register ? "register" : "login"}`, {
        method: "POST",
        body: register
          ? { name: values.name.trim(), email: values.email, password: values.password }
          : { email: values.email, password: values.password },
        authenticated: false,
      }),
    onSuccess: async (auth) => {
      await signIn(auth);
      router.replace(next);
    },
  });

  useEffect(() => {
    if (ready && profile) router.replace(next);
  }, [ready, profile, next, router]);

  if (!ready || profile) return <Loading text="Проверяем сеанс…" />;

  return (
    <main className={s.page}>
      <div className={s.content}>
        <div className={s.brand}>
          <span className={s.icon}>
            <Bug size={22} />
          </span>
          BUG TRACKER
        </div>
        <section className={s.card}>
          <h1>{register ? "Создать аккаунт" : "Вход в аккаунт"}</h1>
          <form
            className={ui.form}
            onSubmit={form.handleSubmit(async (values) => {
              try {
                await mutation.mutateAsync(values);
              } catch (error) {
                serverErrors(error, form.setError);
              }
            })}
            noValidate
          >
            <ErrorMessage error={mutation.error} />
            {params.get("password_changed") === "true" && <Alert info>Пароль изменён.</Alert>}
            {register && (
              <Field label="Имя" error={form.formState.errors.name?.message}>
                <input autoComplete="name" {...form.register("name")} />
              </Field>
            )}
            <Field label="Электронная почта" error={form.formState.errors.email?.message}>
              <input type="email" autoComplete="email" {...form.register("email")} />
            </Field>
            <Field label="Пароль" error={form.formState.errors.password?.message}>
              <input
                type="password"
                autoComplete={register ? "new-password" : "current-password"}
                {...form.register("password")}
              />
            </Field>
            {register && (
              <Field label="Повторите пароль" error={form.formState.errors.confirmation?.message}>
                <input
                  type="password"
                  autoComplete="new-password"
                  {...form.register("confirmation")}
                />
              </Field>
            )}
            <Button className={s.submit} type="submit" loading={mutation.isPending}>
              {register ? "Зарегистрироваться" : "Войти"}
            </Button>
          </form>
          <div className={s.footer}>
            <Link href={register ? "/login" : "/register"}>
              {register ? "Войти" : "Зарегистрироваться"}
            </Link>
          </div>
        </section>
      </div>
    </main>
  );
}
