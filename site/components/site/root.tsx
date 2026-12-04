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

// Privacy-friendly analytics by Plausible, on every page.
const plausibleSrc = "https://psb.djyde.com/js/pa-sl8OTwTXVrBblxgARnMam.js";
const plausibleInit = `window.plausible=window.plausible||function(){(plausible.q=plausible.q||[]).push(arguments)},plausible.init=plausible.init||function(i){plausible.o=i||{}};plausible.init()`;

export function RootDocument({ lang, children }: { lang: Lang; children: ReactNode }) {
  return (
    <html lang={langs[lang].html} data-accent="neutral" suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
        <script async src={plausibleSrc} />
        <script dangerouslySetInnerHTML={{ __html: plausibleInit }} />
      </head>
      <body>{children}</body>
    </html>
  );
}
