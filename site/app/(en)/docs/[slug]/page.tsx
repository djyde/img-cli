import type { Metadata } from "next";
import { DocPage } from "@/components/site/doc-page";
import { docNav, docSlugs } from "@/lib/docs";

type Props = { params: Promise<{ slug: string }> };

export const dynamicParams = false;
export const generateStaticParams = () => docSlugs.map((slug) => ({ slug }));

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  return { title: `${docNav("en").find((p) => p.slug === slug)!.title} · vibetoken-cli` };
}

export default async function Page({ params }: Props) {
  const { slug } = await params;
  return <DocPage lang="en" slug={slug} />;
}
