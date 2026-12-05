// Page metadata shared by every page: canonical URL, hreflang alternates, and
// Open Graph and Twitter cards with the text-only card in public/og.jpg.
import type { Metadata } from "next";
import { type Lang, langs } from "./i18n";

const ogImage = {
  url: "/og.jpg",
  width: 1200,
  height: 630,
  alt: "img-cli: A universal CLI for image, video, and audio generation",
};

const locales = { en: "en_US", zh: "zh_CN" } as const;

// path is the page's path in English, such as "/" or "/docs/quickstart/".
export const localePath = (lang: Lang, path: string) => (lang === "zh" ? "/zh" + path : path);

export interface PageMetadataOptions {
  type?: "website" | "article";
  publishedTime?: string;
  modifiedTime?: string;
  authors?: string[];
  keywords?: string[];
}

export function pageMetadata(lang: Lang, path: string, title: string, description: string, options?: PageMetadataOptions): Metadata {
  const url = localePath(lang, path);
  const type = options?.type ?? "website";
  return {
    title,
    description,
    ...(options?.keywords?.length ? { keywords: options.keywords } : {}),
    alternates: {
      canonical: url,
      languages: { en: path, "zh-CN": localePath("zh", path), "x-default": path },
    },
    openGraph: {
      type,
      siteName: "img-cli",
      title,
      description,
      url,
      locale: locales[lang],
      alternateLocale: locales[langs[lang].other],
      images: [ogImage],
      ...(type === "article"
        ? {
            publishedTime: options?.publishedTime,
            modifiedTime: options?.modifiedTime,
            authors: options?.authors,
          }
        : {}),
    },
    twitter: { card: "summary_large_image", title, description, images: [ogImage] },
  };
}

// Plain text of rendered inline HTML, such as a doc's lead paragraph.
export const htmlToText = (html: string) =>
  html
    .replace(/<[^>]+>/g, "")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, "&");
