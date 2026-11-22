"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { acceptAuth, clearAuth, connectAuth, refreshAccess, request } from "@/shared/api/client";
import type { AuthResult, Profile } from "@/shared/api/types";

type Session = {
  profile: Profile | null;
  ready: boolean;
  logoutRedirect: string | null;
  reload: () => Promise<void>;
  signIn: (auth: AuthResult) => Promise<void>;
  signOut: () => Promise<void>;
};
const SessionContext = createContext<Session | null>(null);

export function SessionProvider({ children }: { children: ReactNode }) {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [ready, setReady] = useState(false);
  const [logoutRedirect, setLogoutRedirect] = useState<string | null>(null);
  const cache = useQueryClient();
  const userId = useRef<string | null>(null);
  const router = useRouter();

  const reload = useCallback(async () => {
    const current = await request<Profile>("/me");
    if (current.id === userId.current) setProfile(current);
  }, []);

  useEffect(() => {
    let active = true;
    const disconnect = connectAuth((event) => {
      if (event.kind === "logout") {
        userId.current = null;
        setLogoutRedirect(event.redirect ?? null);
        cache.clear();
        setProfile(null);
      }
      if (event.kind === "token") {
        setLogoutRedirect(null);
        if (userId.current && userId.current !== event.token.userId) {
          cache.clear();
          setProfile(null);
        }
        userId.current = event.token.userId;
        void request<Profile>("/me")
          .then((current) => {
            if (active && current.id === userId.current) setProfile(current);
          })
          .catch(() => {});
      }
    });

    void refreshAccess()
      .then(() => request<Profile>("/me"))
      .then((current) => {
        if (active && current.id === userId.current) setProfile(current);
      })
      .catch(() => {
        if (active) setProfile(null);
      })
      .finally(() => {
        if (active) setReady(true);
      });

    return () => {
      active = false;
      disconnect();
    };
  }, [cache]);

  const signIn = useCallback(
    async (auth: AuthResult) => {
      cache.clear();
      acceptAuth(auth);
      await reload();
      setReady(true);
    },
    [cache, reload],
  );

  const signOut = useCallback(async () => {
    await request<void>("/auth/logout", { method: "POST" });
    clearAuth("/login");
    cache.clear();
    setProfile(null);
    router.replace("/login");
  }, [cache, router]);

  return (
    <SessionContext.Provider value={{ profile, ready, logoutRedirect, reload, signIn, signOut }}>
      {children}
    </SessionContext.Provider>
  );
}

export function useSession() {
  const value = useContext(SessionContext);
  if (!value) throw new Error("SessionProvider is missing");
  return value;
}
