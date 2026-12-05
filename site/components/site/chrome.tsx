import { SiteFooter } from "@/components/arc/blocks/site-footer/site-footer";
import { SiteHeader } from "@/components/arc/blocks/site-header/site-header";
import { type Lang, github, langs } from "@/lib/i18n";

// The site mark: a terminal prompt, same as the favicon.
function Mark() {
  return (
    <svg width="22" height="22" viewBox="0 0 32 32" aria-hidden="true">
      <rect width="32" height="32" rx="8" fill="currentColor" />
      <path d="M9 11l5 5-5 5M16 22h7" stroke="var(--background)" strokeWidth="2.4" fill="none" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

// `otherHref` is this page in the other language.
export function Header({ lang, current, otherHref }: { lang: Lang; current?: "docs"; otherHref: string }) {
  const l = langs[lang];
  return (
    <SiteHeader
      variant="simple"
      brand={{ name: "imgplug", href: l.home, mark: <Mark /> }}
      items={[
        { value: "docs", label: l.nav.docs, href: `${l.docsBase}installation/` },
        { value: "plugins", label: l.nav.plugins, href: `${l.docsBase}providers/` },
        { value: "github", label: l.nav.github, href: github },
      ]}
      current={current}
      secondaryAction={{ label: l.otherLabel, href: otherHref }}
      primaryAction={{ label: l.nav.install, href: `${l.home}#install` }}
    />
  );
}

export function Footer({ lang }: { lang: Lang }) {
  const l = langs[lang];
  return (
    <SiteFooter
      variant="minimal"
      brand={{ name: "imgplug", href: l.home, mark: <Mark /> }}
      copyright={false}
      links={[
        { label: l.nav.docs, href: `${l.docsBase}installation/` },
        { label: l.nav.plugins, href: `${l.docsBase}providers/` },
        { label: l.nav.github, href: github, external: true },
        { label: l.otherLabel, href: langs[l.other].home },
      ]}
      socials={[]}
      newsletter={null}
      status={null}
    />
  );
}
