import { HeroContent } from "@/components/arc/blocks/hero-section/hero-section";
import { CodeBlock } from "@/components/arc/code-block/code-block";
import { ArrowUpRight } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/arc/tabs/tabs";
import { highlightLines } from "@/lib/highlight";
import { officialProviders } from "@/lib/providers";
import { type Lang, installCommands, langs, pluginCode } from "@/lib/i18n";
import { Footer, Header } from "./chrome";
import { Showcase } from "./demo";
import { HeroDiagram } from "./hero-diagram";
import styles from "./home.module.css";

export function Home({ lang }: { lang: Lang }) {
  const l = langs[lang];
  const providers = officialProviders();
  // The hero diagram shows the best-known vendors; the grid below lists all.
  const featured = ["openai", "google", "fal", "replicate", "openrouter", "elevenlabs"].flatMap((slug) => providers.filter((p) => p.slug === slug));
  return (
    <>
      <Header lang={lang} otherHref={langs[l.other].home} />
      <main>
        <HeroContent
            layout="centered"
            className={styles.hero}
            announcement={
              <a className={styles.sponsor} href="https://nowdex.app/?utm_source=img-cli&utm_medium=sponsorship&utm_campaign=img-cli&utm_content=hero" target="_blank" rel="sponsored noopener">
                <img className={styles.sponsorIcon} src="/sponsors/nowdex.png" width={20} height={20} alt="" />
                <span className={styles.sponsorLabel}>{l.sponsor.label}</span>
                <span className={styles.sponsorName}>Nowdex</span>
                <span className={styles.sponsorDesc}>{l.sponsor.description}</span>
                <ArrowUpRight className={styles.sponsorArrow} size={14} strokeWidth={1.75} aria-hidden="true" />
              </a>
            }
            title={l.hero.title.map((line) => (
              <span key={line} className={styles.heroLine}>
                {line.split("*").map((part, i) => (i % 2 ? <em key={i} className={styles.highlight}>{part}</em> : part))}
              </span>
            ))}
            description={l.hero.description}
            primaryAction={{ label: l.hero.primary, href: "#install" }}
            install={[{ label: "sh", command: installCommands.unix }]}
            media={<HeroDiagram copy={l.hero.diagram} alts={l.hero.alts} providers={featured.map((p) => ({ slug: p.slug, name: p.title, icon: p.icon, invertIcon: p.invertIcon }))} ownHref={`${l.docsBase}writing-providers/`} allHref={`${l.home}providers/`} />}
          />

        <section className={styles.providerSection} aria-label={l.providerGrid.label}>
          <ul className={styles.providerGrid}>
            {providers.map((p) => (
              <li key={p.slug}>
                <a className={styles.providerCell} href={`${l.home}providers/#${p.slug}`}>
                  <span className={styles.providerLogo}>{p.icon ? <img src={p.icon} alt="" width={24} height={24} data-invert={p.invertIcon || undefined} /> : p.title[0]}</span>
                  <span className={styles.providerName}>{p.title}</span>
                </a>
              </li>
            ))}
          </ul>
        </section>

        <section className={styles.section} aria-labelledby="caps-title">
          <div className={`${styles.sectionHead} ${styles.centerHead}`}>
            <h2 id="caps-title" className={styles.h2}>
              {l.caps.title}
            </h2>
            <p className={styles.lead}>{l.caps.description}</p>
          </div>
          <div className={styles.capGrid}>
            {l.caps.items.map((c) => (
              <div key={c.title} className={styles.cap}>
                <div className={styles.capHead}>
                  <h3 className={styles.h3}>{c.title}</h3>
                  <ul className={styles.tags}>
                    {c.tags.map((t) => (
                      <li key={t}>{t}</li>
                    ))}
                  </ul>
                </div>
                <code className={styles.capCode}>{c.code}</code>
                <a className={styles.capLink} href={`${l.docsBase}${c.doc}/`}>
                  {l.caps.docs} <span aria-hidden="true">→</span>
                </a>
              </div>
            ))}
          </div>
          <a className={`${styles.capLink} ${styles.capAll}`} href={`${l.docsBase}commands/`}>
            {l.caps.all} <span aria-hidden="true">→</span>
          </a>
        </section>

        <section className={styles.section} aria-labelledby="demo-title">
          <div className={styles.sectionHead}>
            <h2 id="demo-title" className={styles.h2}>
              {l.demo.title}
            </h2>
            <p className={styles.lead}>{l.demo.description}</p>
          </div>
          <Showcase copy={l.demo} alts={l.hero.alts} />
        </section>

        <section className={styles.section} id="plugins" aria-labelledby="plugins-title">
          <div className={styles.split}>
            <div className={styles.sectionHead}>
              <h2 id="plugins-title" className={styles.h2}>
                {l.plugins.title}
              </h2>
              <p className={styles.lead}>{l.plugins.description}</p>
              <div className={styles.links}>
                <a className={styles.textLink} href={`${l.home}providers/`}>
                  {l.plugins.use} <span aria-hidden="true">→</span>
                </a>
                <a className={styles.textLink} href={`${l.docsBase}writing-providers/`}>
                  {l.plugins.write} <span aria-hidden="true">→</span>
                </a>
              </div>
            </div>
            <CodeBlock code={pluginCode} html={highlightLines(pluginCode, "toml")} filename={l.plugins.file} language="toml" maxLines={16} />
          </div>
        </section>

        <section className={styles.section} id="install" aria-labelledby="install-title">
          <div className={styles.sectionHead}>
            <h2 id="install-title" className={styles.h2}>
              {l.install.title}
            </h2>
            <p className={styles.lead}>{l.install.description}</p>
          </div>
          <Tabs defaultValue="unix" className={styles.tabs}>
            <TabsList aria-label={l.install.tabsLabel}>
              <TabsTrigger value="unix">{l.install.tabs.unix}</TabsTrigger>
              <TabsTrigger value="windows">{l.install.tabs.windows}</TabsTrigger>
              <TabsTrigger value="go">{l.install.tabs.go}</TabsTrigger>
            </TabsList>
            <TabsContent value="unix">
              <CodeBlock code={installCommands.unix} html={highlightLines(installCommands.unix, "sh")} filename="Terminal" language="sh" />
            </TabsContent>
            <TabsContent value="windows">
              <CodeBlock code={installCommands.windows} html={highlightLines(installCommands.windows, "powershell")} filename="PowerShell" language="powershell" />
              <p className={styles.note}>{l.install.windowsNote}</p>
            </TabsContent>
            <TabsContent value="go">
              <CodeBlock code={installCommands.go} html={highlightLines(installCommands.go, "sh")} filename="Terminal" language="sh" />
            </TabsContent>
          </Tabs>
          <div className={`${styles.links} ${styles.installLinks}`}>
            <a className={styles.textLink} href={l.docsBase}>
              {l.install.docs} <span aria-hidden="true">→</span>
            </a>
          </div>
        </section>
      </main>
      <Footer lang={lang} />
    </>
  );
}
