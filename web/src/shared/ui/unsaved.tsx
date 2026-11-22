"use client";

import { useRouter } from "next/navigation";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Button, Dialog, ui } from ".";

const GuardContext = createContext<{
  register: (id: symbol, value: boolean) => void;
  navigate: (href: string, force?: boolean) => void;
  discard: (action: () => void, dirty?: boolean) => void;
} | null>(null);

export function UnsavedProvider({ children }: { children: ReactNode }) {
  const registry = useRef(new Map<symbol, boolean>());
  const [action, setAction] = useState<(() => void) | null>(null);
  const router = useRouter();

  const register = useCallback((id: symbol, value: boolean) => {
    if (value) registry.current.set(id, true);
    else registry.current.delete(id);
  }, []);
  const discard = useCallback((callback: () => void, dirty = registry.current.size > 0) => {
    if (dirty) setAction(() => callback);
    else callback();
  }, []);
  const navigate = useCallback(
    (href: string, force = false) => {
      const perform = () => {
        registry.current.clear();
        router.push(href);
      };
      if (!force && registry.current.size) setAction(() => perform);
      else perform();
    },
    [router],
  );

  useEffect(() => {
    const beforeUnload = (event: BeforeUnloadEvent) => {
      if (!registry.current.size) return;
      event.preventDefault();
      event.returnValue = "";
    };
    const click = (event: MouseEvent) => {
      if (
        !registry.current.size ||
        event.defaultPrevented ||
        event.button !== 0 ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      )
        return;
      const link = (event.target as HTMLElement)?.closest("a");
      if (
        !link ||
        link.target === "_blank" ||
        link.hasAttribute("download") ||
        !link.href.startsWith(location.origin) ||
        link.href === location.href
      )
        return;
      event.preventDefault();
      event.stopImmediatePropagation();
      navigate(link.href.slice(location.origin.length));
    };
    const navigation = (window as Window & { navigation?: EventTarget }).navigation;
    const traverse = (event: Event) => {
      const current = event as Event & { navigationType?: string; destination?: { url: string } };
      if (
        current.navigationType !== "traverse" ||
        !current.cancelable ||
        !registry.current.size ||
        !current.destination
      )
        return;
      current.preventDefault();
      const target = current.destination.url;
      setAction(() => () => {
        registry.current.clear();
        router.push(new URL(target).pathname + new URL(target).search + new URL(target).hash);
      });
    };
    navigation?.addEventListener("navigate", traverse);
    window.addEventListener("beforeunload", beforeUnload);
    document.addEventListener("click", click, true);
    return () => {
      navigation?.removeEventListener("navigate", traverse);
      window.removeEventListener("beforeunload", beforeUnload);
      document.removeEventListener("click", click, true);
    };
  }, [navigate, router]);

  return (
    <GuardContext.Provider value={{ register, navigate, discard }}>
      {children}
      <Dialog
        open={!!action}
        onClose={() => setAction(null)}
        title="Есть несохранённые изменения"
        description="Введённые данные будут потеряны, если вы покинете форму."
      >
        <div className={ui.actions}>
          <Button variant="ghost" onClick={() => setAction(null)}>
            Продолжить редактирование
          </Button>
          <Button
            variant="danger"
            onClick={() => {
              const callback = action;
              setAction(null);
              callback?.();
            }}
          >
            Выйти без сохранения
          </Button>
        </div>
      </Dialog>
    </GuardContext.Provider>
  );
}

export function useNavigation() {
  const value = useContext(GuardContext);
  if (!value) throw new Error("UnsavedProvider is missing");
  return value;
}

export function useUnsavedChanges(dirty: boolean) {
  const id = useRef(Symbol("form"));
  const { register } = useNavigation();
  useEffect(() => {
    const key = id.current;
    register(key, dirty);
    return () => register(key, false);
  }, [dirty, register]);
}
