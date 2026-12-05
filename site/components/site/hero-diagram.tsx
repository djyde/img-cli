// The hero visual: your agent calls img-cli; every provider on the left flows
// into that one CLI, which produces images, video, and audio on the right.
// Pure CSS and SVG.
import { Bot, Play, Plus } from "lucide-react";
import type { Copy } from "@/lib/i18n";
import styles from "./hero-diagram.module.css";

export type DiagramProvider = { slug: string; name: string; icon?: string; invertIcon?: boolean };

// Masked keys in each vendor's own format: the user's keys, one per provider.
const keys: Record<string, string> = {
  openai: "sk-proj-…4f2a",
  google: "AIza…9c1e",
  fal: "fal_…7b3d",
  replicate: "r8_…2e6c",
  openrouter: "sk-or-…8d41",
  elevenlabs: "sk_…51af",
};

const commands = [
  ["image", "-m openai:gpt-image-2.6-flare"],
  ["video", "-m fal:fal-ai/veo3.1"],
  ["speech", "-m elevenlabs:eleven_v4"],
];

// Curves from evenly spaced rows on one side to the middle of the other.
// The SVG stretches to the row's height; strokes keep their width.
function Lines({ count, from, outward }: { count: number; from: "left" | "right"; outward?: boolean }) {
  return (
    <svg className={styles.lines} viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      {Array.from({ length: count }, (_, i) => {
        const y = ((2 * i + 1) / (2 * count)) * 100;
        const d = from === "left" ? `M0 ${y} C 55 ${y}, 45 50, 100 50` : `M0 50 C 55 50, 45 ${y}, 100 ${y}`;
        return (
          <g key={i}>
            <path d={d} className={styles.track} vectorEffect="non-scaling-stroke" />
            <path d={d} className={styles.flow} data-outward={outward || undefined} vectorEffect="non-scaling-stroke" style={{ animationDelay: `${i * -0.35}s` }} />
          </g>
        );
      })}
    </svg>
  );
}

export function HeroDiagram({ copy, alts, providers, ownHref, allHref }: { copy: Copy["hero"]["diagram"]; alts: string[]; providers: DiagramProvider[]; ownHref: string; allHref: string }) {
  return (
    <figure className={styles.diagram} aria-label={copy.label}>
      <div className={styles.column}>
        <p className={styles.heading}>{copy.providers}</p>
        <a className={styles.all} href={allHref}>
          {copy.all} <span aria-hidden="true">→</span>
        </a>
        <ul className={styles.providers}>
          {providers.map((p) => (
            <li key={p.name} className={styles.provider}>
              <span className={styles.logo}>{p.icon ? <img src={p.icon} alt="" width={26} height={26} data-invert={p.invertIcon || undefined} /> : p.name[0]}</span>
              <span>{p.name}</span>
              {keys[p.slug] && (
                <span className={styles.key} title={copy.key}>
                  {keys[p.slug]}
                </span>
              )}
            </li>
          ))}
          <li>
            <a className={styles.provider} data-own="" href={ownHref}>
              <span className={styles.logo}>
                <Plus size={14} strokeWidth={2} aria-hidden="true" />
              </span>
              <span>{copy.own}</span>
              <span className={styles.ownArrow} aria-hidden="true">→</span>
            </a>
          </li>
        </ul>
      </div>

      <Lines count={providers.length + 1} from="left" outward />

      <div className={styles.core}>
        <div className={styles.agent}>
          <Bot size={16} strokeWidth={1.75} aria-hidden="true" />
          <span className={styles.agentLabel}>{copy.agent}</span>
          <span className={styles.agentNames}>{copy.agents}</span>
        </div>
        <span className={styles.wire} aria-hidden="true" />
        <div className={styles.cli}>
          <div className={styles.cliBar}>
            <span className={styles.cliMark}>&gt;_</span> img-cli
          </div>
          <div className={styles.cliBody}>
            {commands.map(([cmd, args]) => (
              <code key={cmd} className={styles.cliLine}>
                <span className={styles.cliCmd}>{cmd}</span> {args}
              </code>
            ))}
          </div>
        </div>
      </div>

      <Lines count={3} from="right" />

      <div className={styles.column}>
        <p className={styles.heading}>{copy.outputs}</p>
        <ul className={styles.outputs}>
          <li className={styles.output}>
            <img className={styles.thumb} src="/hero/1.jpg" alt={alts[0]} width={64} height={64} />
            <span className={styles.outputText}>
              <span className={styles.outputKind}>{copy.image}</span>
              <span className={styles.outputFile}>boat.jpg</span>
            </span>
          </li>
          <li className={styles.output}>
            <span className={styles.thumbWrap}>
              <img className={styles.thumb} src="/hero/3.jpg" alt={alts[2]} width={64} height={64} />
              <span className={styles.play}>
                <Play size={14} strokeWidth={2} fill="currentColor" aria-hidden="true" />
              </span>
            </span>
            <span className={styles.outputText}>
              <span className={styles.outputKind}>{copy.video}</span>
              <span className={styles.outputFile}>alley.mp4 · 6s</span>
            </span>
          </li>
          <li className={styles.output}>
            <span className={styles.wave} aria-hidden="true">
              {Array.from({ length: 9 }, (_, i) => (
                <span key={i} style={{ animationDelay: `${i * -0.13}s` }} />
              ))}
            </span>
            <span className={styles.outputText}>
              <span className={styles.outputKind}>{copy.audio}</span>
              <span className={styles.outputFile}>hello.mp3</span>
            </span>
          </li>
        </ul>
      </div>
    </figure>
  );
}
