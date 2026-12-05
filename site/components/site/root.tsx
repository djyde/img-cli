import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import "@fontsource-variable/inter";
import "@radix-ui/colors/sage-dark.css";
import "@radix-ui/colors/sage-dark-alpha.css";
import "@radix-ui/colors/green-dark.css";
import "@radix-ui/colors/green-dark-alpha.css";
import "@/components/arc/foundation.css";
import "@/app/globals.css";
import type { ReactNode } from "react";
import { type Lang, langs } from "@/lib/i18n";

// Privacy-friendly analytics by Plausible, on every page.
const plausibleSrc = "https://psb.djyde.com/js/pa-sl8OTwTXVrBblxgARnMam.js";
const plausibleInit = `window.plausible=window.plausible||function(){(plausible.q=plausible.q||[]).push(arguments)},plausible.init=plausible.init||function(i){plausible.o=i||{}};plausible.init()`;

export function RootDocument({ lang, children }: { lang: Lang; children: ReactNode }) {
  return (
    // The site has one theme: black and green, from Radix Colors' dark sage and
    // green scales. `.dark` turns on the Radix variables, data-theme Arc's.
    <html lang={langs[lang].html} className="dark" data-theme="dark">
      <head>
        <script async src={plausibleSrc} />
        <script dangerouslySetInnerHTML={{ __html: plausibleInit }} />
      </head>
      <body>{children}</body>
    </html>
  );
}
