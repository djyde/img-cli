import type { Metadata } from "next";
import { BlogPostPage } from "@/components/site/blog-post-page";
import { blogSlugs, getPost } from "@/lib/blog";
import { pageMetadata } from "@/lib/seo";

type Props = { params: Promise<{ slug: string }> };

export const dynamicParams = false;
export const generateStaticParams = () => blogSlugs().map((slug) => ({ slug }));

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const post = getPost("zh", slug);
  return pageMetadata("zh", `/blog/${slug}/`, `${post.title} · img-cli`, post.description, {
    type: "article",
    publishedTime: post.date,
    modifiedTime: post.updated ?? post.date,
    authors: [post.author],
    keywords: post.keywords,
  });
}

export default async function Page({ params }: Props) {
  const { slug } = await params;
  return <BlogPostPage lang="zh" slug={slug} />;
}
