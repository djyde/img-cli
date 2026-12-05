import { ArrowRight } from "lucide-react";
import { blogHref, formatPostDate, getAllPosts } from "@/lib/blog";
import { type Lang, langs } from "@/lib/i18n";
import { Footer, Header } from "./chrome";
import styles from "./blog.module.css";

export function BlogIndexPage({ lang }: { lang: Lang }) {
  const l = langs[lang];
  const b = l.blog;
  const posts = getAllPosts(lang);

  return (
    <>
      <Header lang={lang} current="blog" otherHref={blogHref(l.other)} />
      <main className={styles.indexWrap}>
        <div className={styles.indexHead}>
          <h1 className={styles.indexTitle}>{b.title}</h1>
          <p className={styles.indexLead}>{b.description}</p>
        </div>

        <div className={styles.postList}>
          {posts.map((post) => (
            <a key={post.slug} href={blogHref(lang, post.slug)} className={styles.postCard}>
              <div className={styles.meta}>
                <time dateTime={post.date}>{formatPostDate(post.date, lang)}</time>
                <span>·</span>
                <span>
                  {post.readingTime} {b.minRead}
                </span>
                <span>·</span>
                <span>{post.author}</span>
              </div>
              <h2 className={styles.postTitle}>{post.title}</h2>
              <p className={styles.postDesc}>{post.description}</p>
              <div className={styles.postFoot}>
                <ul className={styles.tags}>
                  {post.tags.map((tag) => (
                    <li key={tag}>{tag}</li>
                  ))}
                </ul>
                <span className={styles.readMore}>
                  {b.readMore} <ArrowRight size={14} strokeWidth={1.75} aria-hidden="true" />
                </span>
              </div>
            </a>
          ))}
        </div>
      </main>
      <Footer lang={lang} />
    </>
  );
}
