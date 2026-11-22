import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { parse } from "yaml";

const settings = parse(readFileSync(resolve(process.cwd(), "../infra/configs/web.yaml"), "utf8"));
const mode = process.env.NODE_ENV === "development" ? "development" : "production";
const upstream = settings.api[mode];

if (
  !upstream ||
  !["auth", "tracker", "notifications"].every((service) => /^https?:\/\//.test(upstream[service]))
) {
  throw new Error("Invalid API upstream in infra/configs/web.yaml");
}

const config = {
  experimental: { proxyClientMaxBodySize: "25mb", proxyTimeout: 300000 },
  poweredByHeader: false,
  devIndicators: false,
  async rewrites() {
    return [
      { source: "/api/v1/auth/:path*", destination: `${upstream.auth}/api/v1/auth/:path*` },
      { source: "/api/v1/me/password", destination: `${upstream.auth}/api/v1/me/password` },
      {
        source: "/api/v1/teams/:teamID/notifications/:path*",
        destination: `${upstream.notifications}/api/v1/teams/:teamID/notifications/:path*`,
      },
      { source: "/api/v1/:path*", destination: `${upstream.tracker}/api/v1/:path*` },
      { source: "/openapi.yaml", destination: `${upstream.tracker}/openapi.yaml` },
    ];
  },
};

export default config;
