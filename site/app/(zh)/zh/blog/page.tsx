import { BlogIndexPage } from "@/components/site/blog-index-page";
import { langs } from "@/lib/i18n";
import { pageMetadata } from "@/lib/seo";

const b = langs.zh.blog;
export const metadata = pageMetadata("zh", "/blog/", b.metaTitle, b.description);

export default function Page() {
  return <BlogIndexPage lang="zh" />;
}
