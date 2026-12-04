import type { NextConfig } from "next";

// A static export: `next build` writes the whole site to out/, which
// worker/index.js serves as Cloudflare assets.
const config: NextConfig = {
  output: "export",
  trailingSlash: true,
  images: { unoptimized: true },
};

export default config;
