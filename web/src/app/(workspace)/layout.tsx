import type { ReactNode } from "react";
import { WorkspaceShell } from "@/shared/ui/shell";

export default function Layout({ children }: { children: ReactNode }) {
  return <WorkspaceShell>{children}</WorkspaceShell>;
}
