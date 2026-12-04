// Serves the static site, plus /install.sh straight from the repository's
// install.sh so `curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash`
// always runs the committed script.
import installScript from "../../install.sh";

// /docs/ and /zh/docs/ open the first doc page.
const docsIndex = { "/docs": "/docs/installation/", "/docs/": "/docs/installation/", "/zh/docs": "/zh/docs/installation/", "/zh/docs/": "/zh/docs/installation/" };

export default {
  async fetch(request, env) {
    const { pathname } = new URL(request.url);
    if (pathname === "/install.sh") {
      return new Response(installScript, {
        headers: {
          "content-type": "text/x-shellscript; charset=utf-8",
          "cache-control": "public, max-age=300",
        },
      });
    }
    if (docsIndex[pathname]) {
      return Response.redirect(new URL(docsIndex[pathname], request.url), 302);
    }
    return env.ASSETS.fetch(request);
  },
};
