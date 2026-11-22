import type { Metadata } from "next";
import type { ReactNode } from "react";
import "@/shared/styles/globals.css";
import { Providers } from "./providers";

export const metadata: Metadata = {
  title: { default: "BugTracker", template: "%s · BugTracker" },
  icons: { icon: "/icon.svg" },
  description: "Команды, проекты и полный цикл работы над багами",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="ru">
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
