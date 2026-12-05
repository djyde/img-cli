// Serves the static site, plus the installers straight from the repository,
// so `curl -fsSL https://img-cli.dev/install.sh | bash` and
// `irm https://img-cli.dev/install.ps1 | iex` always run the
// committed scripts.
import installSh from "../../install.sh";
import installPs1 from "../../install.ps1";

const installers = {
  "/install.sh": [installSh, "text/x-shellscript; charset=utf-8"],
  "/install.ps1": [installPs1, "text/plain; charset=utf-8"],
};

// /docs/ and /zh/docs/ open the first doc page.
const docsIndex = { "/docs": "/docs/installation/", "/docs/": "/docs/installation/", "/zh/docs": "/zh/docs/installation/", "/zh/docs/": "/zh/docs/installation/" };
const redirects = {
  "/blog/claude-nanobanana-gpt-image-openrouter": "/blog/claude-nanobanana-gpt-image/",
  "/blog/claude-nanobanana-gpt-image-openrouter/": "/blog/claude-nanobanana-gpt-image/",
  "/zh/blog/claude-nanobanana-gpt-image-openrouter": "/zh/blog/claude-nanobanana-gpt-image/",
  "/zh/blog/claude-nanobanana-gpt-image-openrouter/": "/zh/blog/claude-nanobanana-gpt-image/",
};

export default {
  async fetch(request, env) {
    const { pathname } = new URL(request.url);
    const installer = installers[pathname];
    if (installer) {
      return new Response(installer[0], {
        headers: { "content-type": installer[1], "cache-control": "public, max-age=300" },
      });
    }
    if (redirects[pathname]) {
      return Response.redirect(new URL(redirects[pathname], request.url), 301);
    }
    if (docsIndex[pathname]) {
      return Response.redirect(new URL(docsIndex[pathname], request.url), 302);
    }
    return env.ASSETS.fetch(request);
  },
};
