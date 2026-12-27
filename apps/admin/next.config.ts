import type { NextConfig } from "next";

const config: NextConfig = {
  transpilePackages: [
    "@qbit/ui",
    "@qbit/shared-types",
    "@qbit/configuration",
    "@qbit/api-client",
  ],
  poweredByHeader: false,
  // Keep static pages and server-rendered routes on the same asset path.
  assetPrefix: process.env.QBIT_ADMIN_ASSET_PREFIX === "/staff" ? "/staff" : "",
};

export default config;
