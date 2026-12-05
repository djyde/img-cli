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

// Sidebar order, in groups. `section` takes one "## " section of a file
// instead of the whole file.
type Group = "start" | "use" | "plugins" | "reference";
const pages: { slug: string; group: Group; en: Source; zh: Source }[] = [
  {
    slug: "installation",
    group: "start",
    en: { file: "README.md", section: "Install", title: "Installation" },
    zh: { file: "README.zh-CN.md", section: "安装", title: "安装" },
  },
  { slug: "quickstart", group: "start", en: { file: "docs/quickstart.md" }, zh: { file: "docs/zh-CN/quickstart.md" } },
  { slug: "how-it-works", group: "start", en: { file: "docs/how-it-works.md" }, zh: { file: "docs/zh-CN/how-it-works.md" } },
  { slug: "generating", group: "use", en: { file: "docs/generating.md" }, zh: { file: "docs/zh-CN/generating.md" } },
  { slug: "ai-agents", group: "use", en: { file: "docs/ai-agents.md" }, zh: { file: "docs/zh-CN/ai-agents.md" } },
  { slug: "providers", group: "plugins", en: { file: "docs/providers.md" }, zh: { file: "docs/zh-CN/providers.md" } },
  { slug: "writing-providers", group: "plugins", en: { file: "docs/writing-providers.md" }, zh: { file: "docs/zh-CN/writing-providers.md" } },
  { slug: "provider-reference", group: "plugins", en: { file: "docs/provider-reference.md" }, zh: { file: "docs/zh-CN/provider-reference.md" } },
  { slug: "reference", group: "reference", en: { file: "docs/reference.md" }, zh: { file: "docs/zh-CN/reference.md" } },
];

export const docSlugs = pages.map((p) => p.slug);

const slugify = (s: string) =>
  s
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, "-")
    .replace(/^-|-$/g, "");

// Every source file a page comes from, mapped to its URL, for link rewriting.
// A page made from one section is also keyed by "file#section", since a link
// to that section lands on the page itself.
const urls = new Map<string, string>();
for (const p of pages) {
  for (const lang of ["en", "zh"] as const) {
    const { file, section } = p[lang];
    const url = langs[lang].docsBase + p.slug + "/";
    urls.set(path.join(repo, file) + (section ? "#" + slugify(section) : ""), url);
  }
}

const md = new MarkdownIt({
  html: false,
  linkify: true,
  highlight: (code, lang) => (lang ? highlight(code.replace(/\n$/, ""), lang) : ""),
}).use(anchor, { level: [2, 3], slugify });

// Resolve a relative .md link to its site URL, or to GitHub for files the site
// does not render. Absolute URLs, anchors, and root paths stay as they are.
function resolveLink(href: string, fromFile: string): string {
  if (/^[a-z]+:|^#|^\//i.test(href)) return href;
  const [file, hash] = href.split("#");
  const abs = path.resolve(path.dirname(fromFile), file);
  const section = hash && urls.get(abs + "#" + slugify(decodeURIComponent(hash)));
  if (section) return section;
  const url = urls.get(abs) ?? github + path.relative(repo, abs);
  return url + (hash ? "#" + hash : "");
}

type Rule = NonNullable<typeof md.renderer.rules.link_open>;
const renderLink: Rule = md.renderer.rules.link_open ?? ((t, i, o, _e, self) => self.renderToken(t, i, o));
const linkOpen: Rule = (tokens, i, opts, env, self) => {
  const href = tokens[i].attrGet("href") as string | null;
  if (href) tokens[i].attrSet("href", resolveLink(href, (env as { file: string }).file));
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

export type DocLink = { slug: string; title: string; group: Group };
export type Doc = DocLink & { lead?: string; html: string; toc: { id: string; title: string }[] };

export function docNav(lang: Lang): DocLink[] {
  return pages.map((p) => ({ slug: p.slug, group: p.group, title: p[lang].title ?? source(p[lang]).match(/^# (.+)$/m)![1] }));
}

// Every doc page in one language as a single Markdown file, in sidebar order,
// with relative links made absolute so it reads on its own (served as /llms.txt).
export function allDocsMarkdown(lang: Lang, site: string): string {
  return pages
    .map((p) => {
      const file = path.join(repo, p[lang].file);
      const text = source(p[lang]).replace(/\]\(([^)\s]+)\)/g, (_, href: string) => {
        const url = resolveLink(href, file);
        return `](${url.startsWith("/") ? site + url : url})`;
      });
      return `<!-- ${site}${langs[lang].docsBase}${p.slug}/ -->\n${text.trim()}\n`;
    })
    .join("\n");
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
  return { slug, group: page.group, title, lead, html, toc };
}
