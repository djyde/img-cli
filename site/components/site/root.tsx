import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import "@fontsource-variable/inter";
import "@/components/arc/foundation.css";
import "@/app/globals.css";
import type { ReactNode } from "react";
import { type Lang, langs } from "@/lib/i18n";

// Arc switches themes with data-theme on <html>. The site follows the system
// setting, so set it before first paint and keep it in sync.
const themeScript = `(()=>{const m=matchMedia("(prefers-color-scheme: dark)");const s=()=>document.documentElement.dataset.theme=m.matches?"dark":"light";s();m.addEventListener("change",s)})()`;

export function RootDocument({ lang, children }: { lang: Lang; children: ReactNode }) {
  return (
    <html lang={langs[lang].html} data-accent="neutral" suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
      </head>
      <body>{children}</body>
    </html>
  );
}
