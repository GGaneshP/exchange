import type { NextConfig } from "next";
const config: NextConfig = { transpilePackages: ["@qbit/ui","@qbit/shared-types","@qbit/configuration","@qbit/api-client"], poweredByHeader: false };
export default config;
