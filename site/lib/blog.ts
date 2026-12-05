// Renders blog posts from site/content/blog/*.md (and zh-CN/*.md) at build time.
import fs from "node:fs";
import path from "node:path";
import MarkdownIt from "markdown-it";
import anchor from "markdown-it-anchor";
import { highlight } from "./highlight";
import { type Lang, langs } from "./i18n";

const contentDir = path.join(process.cwd(), "content", "blog");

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

export interface BlogPostMeta {
  slug: string;
  title: string;
  description: string;
  date: string;
  updated?: string;
  author: string;
  readingTime: number;
  pinned?: boolean;
  tags: string[];
  keywords: string[];
}

export interface BlogPost extends BlogPostMeta {
  html: string;
  toc: { id: string; title: string }[];
}

export const blogHref = (lang: Lang, slug?: string) =>
  `${langs[lang].home}blog/${slug ? `${slug}/` : ""}`;

function postDir(lang: Lang): string {
  return lang === "zh" ? path.join(contentDir, "zh-CN") : contentDir;
}

function parseFrontmatter(raw: string): { meta: Record<string, string | string[]>; body: string } {
  const match = raw.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n+([\s\S]*)$/);
  if (!match) throw new Error("Blog post is missing YAML frontmatter");
  const [, header, body] = match;
  const meta: Record<string, string | string[]> = {};
  let currentListKey: string | null = null;

  for (const line of header.split(/\r?\n/)) {
    const itemMatch = line.match(/^\s*-\s+(.+)$/);
    if (itemMatch && currentListKey) {
      const val = itemMatch[1].trim().replace(/^["']|["']$/g, "");
      (meta[currentListKey] as string[]).push(val);
      continue;
    }
    currentListKey = null;
    const kvMatch = line.match(/^([a-zA-Z0-9_]+):\s*(.*)$/);
    if (!kvMatch) continue;
    const [, key, rawVal] = kvMatch;
    const val = rawVal.trim();
    if (!val) {
      meta[key] = [];
      currentListKey = key;
    } else if (val.startsWith("[") && val.endsWith("]")) {
      meta[key] = val
        .slice(1, -1)
        .split(",")
        .map((s) => s.trim().replace(/^["']|["']$/g, ""))
        .filter(Boolean);
    } else {
      meta[key] = val.replace(/^["']|["']$/g, "");
    }
  }
  return { meta, body };
}

function asString(val: string | string[] | undefined, fallback = ""): string {
  return typeof val === "string" ? val : fallback;
}

function asArray(val: string | string[] | undefined): string[] {
  return Array.isArray(val) ? val : val ? [val] : [];
}

function estimateReadingTime(body: string, lang: Lang): number {
  const plain = body.replace(/```[\s\S]*?```/g, "").replace(/[#>*_`[\]()|-]/g, "");
  if (lang === "zh") {
    const cjk = (plain.match(/[\u4e00-\u9fff]/g) ?? []).length;
    const latin = plain.replace(/[\u4e00-\u9fff]/g, " ").trim().split(/\s+/).filter(Boolean).length;
    return Math.max(1, Math.round(cjk / 400 + latin / 200));
  }
  const words = plain.trim().split(/\s+/).filter(Boolean).length;
  return Math.max(1, Math.round(words / 220));
}

export function blogSlugs(): string[] {
  if (!fs.existsSync(contentDir)) return [];
  return fs
    .readdirSync(contentDir)
    .filter((f) => f.endsWith(".md"))
    .map((f) => f.replace(/\.md$/, ""));
}

export function getAllPosts(lang: Lang): BlogPostMeta[] {
  const dir = postDir(lang);
  if (!fs.existsSync(dir)) return [];
  return blogSlugs()
    .flatMap((slug): BlogPostMeta[] => {
      const file = path.join(dir, `${slug}.md`);
      if (!fs.existsSync(file)) return [];
      const { meta, body } = parseFrontmatter(fs.readFileSync(file, "utf8"));
      return [
        {
          slug,
          title: asString(meta.title, slug),
          description: asString(meta.description),
          date: asString(meta.date),
          updated: asString(meta.updated) || undefined,
          author: asString(meta.author, "img-cli"),
          readingTime: Number(asString(meta.readingTime)) || estimateReadingTime(body, lang),
          pinned: asString(meta.pinned) === "true",
          tags: asArray(meta.tags),
          keywords: asArray(meta.keywords),
        },
      ];
    })
    .sort((a, b) => Number(Boolean(b.pinned)) - Number(Boolean(a.pinned)) || b.date.localeCompare(a.date));
}

export function getPost(lang: Lang, slug: string): BlogPost {
  const file = path.join(postDir(lang), `${slug}.md`);
  if (!fs.existsSync(file)) throw new Error(`unknown blog post ${lang}/${slug}`);
  const { meta, body } = parseFrontmatter(fs.readFileSync(file, "utf8"));
  const html = md.render(body);
  const toc = [...html.matchAll(/<h2 id="([^"]+)"[^>]*>([\s\S]*?)<\/h2>/g)].map((m) => ({
    id: m[1],
    title: m[2].replace(/<[^>]+>/g, "").replace(/&amp;/g, "&"),
  }));
  return {
    slug,
    title: asString(meta.title, slug),
    description: asString(meta.description),
    date: asString(meta.date),
    updated: asString(meta.updated) || undefined,
    author: asString(meta.author, "img-cli"),
    readingTime: Number(asString(meta.readingTime)) || estimateReadingTime(body, lang),
    tags: asArray(meta.tags),
    keywords: asArray(meta.keywords),
    html,
    toc,
  };
}

export function formatPostDate(date: string, lang: Lang): string {
  const d = new Date(`${date}T00:00:00Z`);
  return new Intl.DateTimeFormat(lang === "zh" ? "zh-CN" : "en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  }).format(d);
}
