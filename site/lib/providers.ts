// The official providers, read from providers/*.toml at build time, so a new
// file in that folder shows up on the Providers page without code changes.
import fs from "node:fs";
import path from "node:path";
import { github } from "./i18n";

const dir = path.resolve(process.cwd(), "..", "providers");
const order = ["vibetoken", "routerbase", "grsai", "laozhang", "aihubmix", "elevenlabs"];
// Referral links used instead of a provider's homepage.
const referral: Record<string, string> = { vibetoken: "https://vibetoken.cn/ref/1a64d03b-c1cd-40e4-ac6d-267f48426b76" };
// Logos that are a black mark on transparent; the dark site shows them inverted.
const blackLogos = ["vibetoken", "grsai", "elevenlabs", "google", "luma", "openrouter", "replicate"];

export type ProviderInfo = {
  slug: string;
  title: string;
  description?: string;
  homepage?: string;
  baseUrl: string;
  keyUrl?: string;
  extends?: string;
  hosts: string[];
  file: string;
  /** The logo in public/providers, when there is one. */
  icon?: string;
  /** The logo is black on transparent, so draw it inverted. */
  invertIcon: boolean;
};

// The value of `key = "..."` in one TOML section ("" is the top level).
function value(sections: Map<string, string>, section: string, key: string): string | undefined {
  return sections.get(section)?.match(new RegExp(`^${key}\\s*=\\s*"([^"]*)"`, "m"))?.[1];
}

function parse(slug: string, text: string): ProviderInfo {
  // split() with a capture group returns [top, name1, body1, name2, body2, ...].
  const parts = text.split(/^\[([^\]\n]+)\]\s*$/m);
  const sections = new Map<string, string>([["", parts[0]]]);
  for (let i = 1; i < parts.length; i += 2) sections.set(parts[i].trim(), parts[i + 1]);
  const hosts = [...(sections.get("hosts") ?? "").matchAll(/^([\w-]+)\s*=/gm)].map((m) => m[1]);
  return {
    slug,
    title: value(sections, "", "title") ?? slug,
    description: value(sections, "", "description"),
    homepage: referral[slug] ?? value(sections, "", "homepage"),
    baseUrl: value(sections, "", "base_url") ?? "",
    keyUrl: value(sections, "auth", "key_url"),
    extends: value(sections, "", "extends"),
    hosts,
    file: `${github}/blob/main/providers/${slug}.toml`,
    invertIcon: blackLogos.includes(slug),
    icon: [".svg", ".png"].map((ext) => `/providers/${slug}${ext}`).find((f) => fs.existsSync(path.join(process.cwd(), "public", f))),
  };
}

export function officialProviders(): ProviderInfo[] {
  const rank = (s: string) => (order.includes(s) ? order.indexOf(s) : order.length);
  return fs
    .readdirSync(dir)
    .filter((f) => f.endsWith(".toml"))
    .map((f) => f.replace(/\.toml$/, ""))
    .sort((a, b) => rank(a) - rank(b) || a.localeCompare(b))
    .map((slug) => parse(slug, fs.readFileSync(path.join(dir, `${slug}.toml`), "utf8")));
}
