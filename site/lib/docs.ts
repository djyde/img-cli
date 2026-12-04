// Renders the repository's Markdown docs into site pages at build time, so
// docs/*.md (and the README's install section) stay the single source.
//
//   docs/<page>.md        -> /docs/<page>/
//   docs/zh-CN/<page>.md  -> /zh/docs/<page>/
import fs from "node:fs";
import path from "node:path";
import MarkdownIt from "markdown-it";
import anchor from "markdown-it-anchor";
import { highlight } from "./highlight";
import { type Lang, langs } from "./i18n";

const repo = path.resolve(process.cwd(), "..");
const github = "https://github.com/djyde/vibetoken-cli/blob/main/";

type Source = { file: string; section?: string; title?: string };

// Sidebar order. `section` takes one "## " section of a file instead of the
// whole file.
const pages: { slug: string; en: Source; zh: Source }[] = [
  {
    slug: "installation",
    en: { file: "README.md", section: "Install", title: "Installation" },
    zh: { file: "README.zh-CN.md", section: "安装", title: "安装" },
  },
  { slug: "quickstart", en: { file: "docs/quickstart.md" }, zh: { file: "docs/zh-CN/quickstart.md" } },
  { slug: "authentication", en: { file: "docs/authentication.md" }, zh: { file: "docs/zh-CN/authentication.md" } },
  { slug: "models", en: { file: "docs/models.md" }, zh: { file: "docs/zh-CN/models.md" } },
  { slug: "generating", en: { file: "docs/generating.md" }, zh: { file: "docs/zh-CN/generating.md" } },
  { slug: "billing", en: { file: "docs/billing.md" }, zh: { file: "docs/zh-CN/billing.md" } },
  { slug: "ai-agents", en: { file: "docs/ai-agents.md" }, zh: { file: "docs/zh-CN/ai-agents.md" } },
  { slug: "reference", en: { file: "docs/reference.md" }, zh: { file: "docs/zh-CN/reference.md" } },
];

export const docSlugs = pages.map((p) => p.slug);

// Every source file a page comes from, mapped to its URL, for link rewriting.
const urls = new Map<string, string>();
for (const p of pages) {
  for (const lang of ["en", "zh"] as const) urls.set(path.join(repo, p[lang].file), langs[lang].docsBase + p.slug + "/");
}

const slugify = (s: string) =>
  s
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, "-")
    .replace(/^-|-$/g, "");

const md = new MarkdownIt({
  html: false,
  linkify: true,
  highlight: (code, lang) => (lang ? highlight(code.replace(/\n$/, ""), lang) : ""),
}).use(anchor, { level: [2, 3], slugify });

// Rewrite relative .md links to site URLs, or to GitHub for files the site
// does not render.
type Rule = NonNullable<typeof md.renderer.rules.link_open>;
const renderLink: Rule = md.renderer.rules.link_open ?? ((t, i, o, _e, self) => self.renderToken(t, i, o));
const linkOpen: Rule = (tokens, i, opts, env, self) => {
  const href = tokens[i].attrGet("href") as string | null;
  if (href && !/^[a-z]+:|^#|^\//i.test(href)) {
    const [file, hash] = href.split("#");
    const abs = path.resolve(path.dirname((env as { file: string }).file), file);
    const url = urls.get(abs) ?? github + path.relative(repo, abs);
    tokens[i].attrSet("href", url + (hash ? "#" + hash : ""));
  }
  return renderLink(tokens, i, opts, env, self);
};
md.renderer.rules.link_open = linkOpen;

function source(spec: Source): string {
  let text = fs.readFileSync(path.join(repo, spec.file), "utf8");
  if (spec.section) {
    const start = text.indexOf(`\n## ${spec.section}\n`);
    if (start < 0) throw new Error(`no "## ${spec.section}" section in ${spec.file}`);
    const rest = text.slice(start + 1);
    const end = rest.indexOf("\n## ", 1);
    text = `# ${spec.title}\n` + (end < 0 ? rest : rest.slice(0, end)).replace(/^## .*\n/, "").replace(/^### /gm, "## ");
  }
  // The header has a language switch; drop the one at the top of each doc.
  return text.replace(/^\[(中文|English)\]\([^)]*\)\n+/m, "");
}

export type DocLink = { slug: string; title: string };
export type Doc = DocLink & { lead?: string; html: string; toc: { id: string; title: string }[] };

export function docNav(lang: Lang): DocLink[] {
  return pages.map((p) => ({ slug: p.slug, title: p[lang].title ?? source(p[lang]).match(/^# (.+)$/m)![1] }));
}

export function getDoc(lang: Lang, slug: string): Doc {
  const page = pages.find((p) => p.slug === slug);
  if (!page) throw new Error(`unknown doc ${slug}`);
  const spec = page[lang];
  let text = source(spec);
  // The page header renders the title and the first paragraph, as Arc docs do.
  const title = text.match(/^# (.+)$/m)![1];
  text = text.replace(/^# .+\n+/m, "");
  const leadMatch = text.match(/^(?!#|```|[-*>|]|\d+\.)(.+(?:\n(?!\n).+)*)\n\n/);
  const env = { file: path.join(repo, spec.file) };
  const lead = leadMatch ? md.renderInline(leadMatch[1], env) : undefined;
  if (leadMatch) text = text.slice(leadMatch[0].length);
  const html = md.render(text, env);
  const toc = [...html.matchAll(/<h2 id="([^"]+)"[^>]*>([\s\S]*?)<\/h2>/g)].map((m) => ({ id: m[1], title: m[2].replace(/<[^>]+>/g, "").replace(/&amp;/g, "&") }));
  return { slug, title, lead, html, toc };
}
