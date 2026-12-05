import { ArrowLeft, ArrowRight, ArrowUp } from "lucide-react";
import { Breadcrumb } from "@/components/arc/breadcrumb/breadcrumb";
import { blogHref, formatPostDate, getAllPosts, getPost } from "@/lib/blog";
import { type Lang, langs, site } from "@/lib/i18n";
import { Footer, Header } from "./chrome";
import docsStyles from "./docs.module.css";
import styles from "./blog.module.css";

export function BlogPostPage({ lang, slug }: { lang: Lang; slug: string }) {
  const l = langs[lang];
  const b = l.blog;
  const post = getPost(lang, slug);
  const related = getAllPosts(lang).filter((p) => p.slug !== slug);
  const canonicalUrl = site + blogHref(lang, slug);

  const jsonLd = {
    "@context": "https://schema.org",
    "@type": "TechArticle",
    headline: post.title,
    description: post.description,
    datePublished: post.date,
    dateModified: post.updated ?? post.date,
    inLanguage: l.html,
    author: { "@type": "Person", name: post.author },
    publisher: { "@type": "Organization", name: "img-cli", url: site },
    mainEntityOfPage: canonicalUrl,
    keywords: post.keywords.join(", "),
  };

  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }} />
      <Header lang={lang} current="blog" otherHref={blogHref(l.other, slug)} />
      <div className={styles.articleLayout}>
        <main className={styles.articleMain}>
          <Breadcrumb items={[{ label: b.title, href: blogHref(lang) }, { label: post.title }]} />
          <header className={styles.articleHeader}>
            <div className={styles.meta}>
              <time dateTime={post.date}>{formatPostDate(post.date, lang)}</time>
              <span>·</span>
              <span>
                {post.readingTime} {b.minRead}
              </span>
              <span>·</span>
              <span>{post.author}</span>
            </div>
            <h1 className={styles.articleTitle}>{post.title}</h1>
            <p className={styles.articleLead}>{post.description}</p>
            {post.tags.length > 0 && (
              <ul className={styles.tags}>
                {post.tags.map((tag) => (
                  <li key={tag}>{tag}</li>
                ))}
              </ul>
            )}
          </header>

          <article className={docsStyles.prose} dangerouslySetInnerHTML={{ __html: post.html }} />

          {related.length > 0 && (
            <section className={styles.related} aria-label={b.relatedPosts}>
              <h2 className={styles.relatedTitle}>{b.relatedPosts}</h2>
              <div className={styles.relatedGrid}>
                {related.map((item) => (
                  <a key={item.slug} href={blogHref(lang, item.slug)} className={styles.relatedCard}>
                    <span className={styles.relatedName}>{item.title}</span>
                    <span className={styles.relatedDesc}>{item.description}</span>
                    <span className={styles.readMore}>
                      {b.readMore} <ArrowRight size={13} strokeWidth={1.75} aria-hidden="true" />
                    </span>
                  </a>
                ))}
              </div>
            </section>
          )}

          <section className={styles.cta} aria-label={b.ctaTitle}>
            <h2 className={styles.ctaTitle}>{b.ctaTitle}</h2>
            <p className={styles.ctaBody}>{b.ctaBody}</p>
            <div className={styles.ctaActions}>
              <a className={styles.ctaPrimary} href={`${l.docsBase}ai-agents/`}>
                {b.ctaPrimary}
              </a>
              <a className={styles.ctaSecondary} href={`${l.home}providers/`}>
                {b.ctaSecondary} <span aria-hidden="true">→</span>
              </a>
            </div>
          </section>

          <a href={blogHref(lang)} className={styles.backLink}>
            <ArrowLeft size={14} strokeWidth={1.75} aria-hidden="true" /> {b.backToBlog}
          </a>
        </main>

        <aside className={docsStyles.toc}>
          {post.toc.length > 0 && (
            <nav aria-label={b.onThisPage}>
              <p className={docsStyles.tocTitle}>{b.onThisPage}</p>
              {post.toc.map((h) => (
                <a key={h.id} href={`#${h.id}`} className={docsStyles.tocLink}>
                  {h.title}
                </a>
              ))}
              <a href="#" className={docsStyles.top}>
                {b.backToTop} <ArrowUp size={12} strokeWidth={1.75} aria-hidden="true" />
              </a>
            </nav>
          )}
        </aside>
      </div>
      <Footer lang={lang} />
    </>
  );
}
