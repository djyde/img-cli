import { SiteFooter } from "@/components/arc/blocks/site-footer/site-footer";
import { type Lang, github, langs, x } from "@/lib/i18n";
import styles from "./chrome.module.css";

// The site mark: a terminal prompt, same as the favicon.
function Mark() {
  return (
    <svg width="22" height="22" viewBox="0 0 32 32" aria-hidden="true">
      <rect width="32" height="32" fill="var(--accent)" />
      <path d="M9 11l5 5-5 5M16 22h7" stroke="var(--accent-foreground)" strokeWidth="2.6" fill="none" strokeLinecap="square" strokeLinejoin="miter" />
    </svg>
  );
}

function GitHubMark() {
  return (
    <svg width="18" height="18" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
      <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z" />
    </svg>
  );
}

function XMark() {
  return (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z" />
    </svg>
  );
}

// `otherHref` is this page in the other language.
export function Header({ lang, current, otherHref }: { lang: Lang; current?: "docs" | "plugins" | "blog"; otherHref: string }) {
  const l = langs[lang];
  const nav = [
    { value: "docs", label: l.nav.docs, href: l.docsBase },
    { value: "plugins", label: l.nav.plugins, href: `${l.home}providers/` },
    { value: "blog", label: l.nav.blog, href: `${l.home}blog/` },
  ];
  return (
    <header className={styles.header}>
      <div className={styles.bar}>
        <a className={styles.brand} href={l.home}>
          <Mark />
          img-cli
        </a>
        <nav className={styles.nav} aria-label={l.nav.label}>
          {nav.map((item) => (
            <a key={item.value} className={styles.navLink} href={item.href} aria-current={current === item.value ? "page" : undefined}>
              {item.label}
            </a>
          ))}
        </nav>
        <div className={styles.actions}>
          <a className={styles.lang} href={otherHref} hrefLang={langs[l.other].html} lang={langs[l.other].html}>
            {l.otherLabel}
          </a>
          <a className={styles.icon} href={x} target="_blank" rel="noopener" aria-label="X">
            <XMark />
          </a>
          <a className={styles.icon} href={github} target="_blank" rel="noopener" aria-label="GitHub">
            <GitHubMark />
          </a>
          <a className={styles.install} href={`${l.home}#install`}>
            {l.nav.install}
          </a>
        </div>
      </div>
    </header>
  );
}

export function Footer({ lang }: { lang: Lang }) {
  const l = langs[lang];
  const f = l.footer;
  const doc = (slug: string) => `${l.docsBase}${slug}/`;
  return (
    <SiteFooter
      variant="columns"
      className={styles.footer}
      brand={{ name: "img-cli", href: l.home, mark: <Mark /> }}
      tagline={f.tagline}
      columns={[
        {
          title: f.product,
          links: [
            { label: f.links.install, href: `${l.home}#install` },
            { label: f.links.providers, href: `${l.home}providers/` },
            { label: f.links.blog, href: `${l.home}blog/` },
            { label: f.links.llms, href: "/llms.txt" },
          ],
        },
        {
          title: f.docs,
          links: [
            { label: f.links.quickstart, href: doc("quickstart") },
            { label: f.links.commands, href: doc("commands") },
            { label: f.links.agents, href: doc("ai-agents") },
            { label: f.links.troubleshooting, href: doc("troubleshooting") },
          ],
        },
        {
          title: f.community,
          links: [
            { label: f.links.writing, href: doc("writing-providers") },
            { label: f.links.reference, href: doc("provider-reference") },
            { label: f.links.issues, href: `${github}/issues`, external: true },
            { label: f.links.releases, href: `${github}/releases`, external: true },
          ],
        },
      ]}
      legal={[{ label: l.otherLabel, href: langs[l.other].home }]}
      socials={[{ label: "X", href: x, external: true, icon: <XMark /> }, { label: "GitHub", href: github, external: true, icon: <GitHubMark /> }]}
      newsletter={null}
      status={null}
      year={2026}
    />
  );
}
