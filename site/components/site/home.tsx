import { CtaSection } from "@/components/arc/blocks/cta-section/cta-section";
import { HeroContent } from "@/components/arc/blocks/hero-section/hero-section";
import { CodeBlock } from "@/components/arc/code-block/code-block";
import { ArrowUpRight } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/arc/tabs/tabs";
import { highlightLines } from "@/lib/highlight";
import { type Lang, installCommands, langs, pluginCode } from "@/lib/i18n";
import { agentPrompt } from "@/lib/agent-prompt";
import { AgentInstall } from "./agent-install";
import { Footer, Header } from "./chrome";
import { Showcase } from "./demo";
import styles from "./home.module.css";

export function Home({ lang }: { lang: Lang }) {
  const l = langs[lang];
  const docs = `${l.docsBase}installation/`;
  return (
    <>
      <Header lang={lang} otherHref={langs[l.other].home} />
      <main>
        <HeroContent
            layout="centered"
            className={styles.hero}
            announcement={
              <a className={styles.sponsor} href="https://nowdex.app/?utm_source=imgplug&utm_medium=sponsorship&utm_campaign=imgplug&utm_content=hero" target="_blank" rel="sponsored noopener">
                <img className={styles.sponsorIcon} src="/sponsors/nowdex.png" width={20} height={20} alt="" />
                <span className={styles.sponsorLabel}>{l.sponsor.label}</span>
                <span className={styles.sponsorName}>Nowdex</span>
                <span className={styles.sponsorDesc}>{l.sponsor.description}</span>
                <ArrowUpRight className={styles.sponsorArrow} size={14} strokeWidth={1.75} aria-hidden="true" />
              </a>
            }
            title={l.hero.title}
            description={l.hero.description}
            primaryAction={{ label: l.hero.primary, href: "#start" }}
            secondaryAction={<AgentInstall copy={l.agentInstall} prompt={agentPrompt(lang)} />}
          />

        <section className={styles.section} aria-labelledby="demo-title">
          <div className={styles.sectionHead}>
            <h2 id="demo-title" className={styles.h2}>
              {l.demo.title}
            </h2>
            <p className={styles.lead}>{l.demo.description}</p>
          </div>
          <Showcase copy={l.demo} alts={l.hero.alts} />
        </section>

        <section className={styles.section} id="services" aria-labelledby="services-title">
          <div className={styles.sectionHead}>
            <h2 id="services-title" className={styles.h2}>
              {l.services.title}
            </h2>
            <p className={styles.lead}>{l.services.description}</p>
          </div>
          <div className={styles.cards}>
            {[...l.services.cards, l.services.own].map((c) => (
              <a key={c.slug} className={styles.card} data-own={c === l.services.own ? "" : undefined} href={c === l.services.own ? "#plugins" : `${l.docsBase}providers/`}>
                <span className={styles.cardVendor}>{c.vendor}</span>
                <span className={styles.cardBody}>{c.body}</span>
              </a>
            ))}
          </div>
        </section>

        <section className={styles.section} id="start" aria-labelledby="start-title">
          <div className={styles.sectionHead}>
            <h2 id="start-title" className={styles.h2}>
              {l.start.title}
            </h2>
            <p className={styles.lead}>{l.start.description}</p>
          </div>
          <ol className={styles.steps}>
            {l.start.steps.map((step) => (
              <li key={step.title} className={styles.step}>
                <h3 className={styles.h3}>{step.title}</h3>
                <p className={styles.featureBody}>{step.body}</p>
              </li>
            ))}
          </ol>
          <div className={styles.links}>
            <AgentInstall copy={l.agentInstall} prompt={agentPrompt(lang)} />
            <a className={styles.textLink} href={`${l.docsBase}quickstart/`}>
              {l.start.link} <span aria-hidden="true">→</span>
            </a>
          </div>
        </section>

        <section className={styles.section} aria-labelledby="features-title">
          <div className={styles.sectionHead}>
            <h2 id="features-title" className={styles.h2}>
              {l.features.title}
            </h2>
            <p className={styles.lead}>{l.features.description}</p>
          </div>
          <div className={styles.steps}>
            {l.features.items.map((item) => (
              <div key={item.title} className={styles.step} data-plain="">
                <h3 className={styles.h3}>{item.title}</h3>
                <p className={styles.featureBody}>{item.description}</p>
              </div>
            ))}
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
        </section>

        <section className={`${styles.section} ${styles.split}`} id="plugins" aria-labelledby="plugins-title">
          <div className={styles.sectionHead}>
            <h2 id="plugins-title" className={styles.h2}>
              {l.plugins.title}
            </h2>
            <p className={styles.lead}>{l.plugins.description}</p>
            <ul className={styles.points}>
              {l.plugins.points.map((p) => (
                <li key={p}>{p}</li>
              ))}
            </ul>
            <div className={styles.links}>
              <a className={styles.textLink} href={`${l.docsBase}writing-providers/`}>
                {l.plugins.write} <span aria-hidden="true">→</span>
              </a>
              <a className={styles.textLink} href={`${l.docsBase}providers/`}>
                {l.plugins.use} <span aria-hidden="true">→</span>
              </a>
            </div>
          </div>
          <CodeBlock code={pluginCode} html={highlightLines(pluginCode, "toml")} filename={l.plugins.file} language="toml" maxLines={18} />
        </section>

        <div className={styles.ctaFrame}>
          <CtaSection
            variant="centered"
            title={l.cta.title}
            description={l.cta.description}
            primaryAction={{ label: l.cta.primary, href: docs }}
            secondaryAction={{ label: l.cta.secondary, href: `${l.docsBase}writing-providers/` }}
            note=""
            faces={[]}
          />
        </div>
      </main>
      <Footer lang={lang} />
    </>
  );
}
