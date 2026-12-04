import type { Metadata } from "next";
import type { ReactNode } from "react";
import { RootDocument } from "@/components/site/root";
import { langs, site } from "@/lib/i18n";

const l = langs.zh;
export const metadata: Metadata = {
  metadataBase: new URL(site),
  title: l.meta.title,
  description: l.meta.description,
  icons: { icon: "/favicon.svg" },
};

export default function Layout({ children }: { children: ReactNode }) {
  return <RootDocument lang="zh">{children}</RootDocument>;
}
