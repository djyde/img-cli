import type { Metadata } from "next";
import { DocPage } from "@/components/site/doc-page";
import { docSlugs, getDoc } from "@/lib/docs";
import { langs } from "@/lib/i18n";
import { htmlToText, pageMetadata } from "@/lib/seo";

type Props = { params: Promise<{ slug: string }> };

export const dynamicParams = false;
export const generateStaticParams = () => docSlugs.map((slug) => ({ slug }));

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const doc = getDoc("en", slug);
  const description = doc.lead ? htmlToText(doc.lead) : langs.en.meta.description;
  return pageMetadata("en", `/docs/${slug}/`, `${doc.title} · vibetoken-cli`, description);
}

export default async function Page({ params }: Props) {
  const { slug } = await params;
  return <DocPage lang="en" slug={slug} />;
}
