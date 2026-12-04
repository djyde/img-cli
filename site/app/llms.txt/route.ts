import { allDocsMarkdown } from "@/lib/docs";
import { langs, site } from "@/lib/i18n";

export const dynamic = "force-static";

// The full English docs in one file for AI agents, rebuilt from docs/*.md on
// every `next build`.
export function GET() {
  const { meta } = langs.en;
  const body = `# ${meta.title}\n\n> ${meta.description}\n\n${allDocsMarkdown("en", site)}`;
  return new Response(body, { headers: { "content-type": "text/plain; charset=utf-8" } });
}
