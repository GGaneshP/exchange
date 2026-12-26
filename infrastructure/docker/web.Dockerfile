FROM node:24-alpine
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
RUN corepack enable
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY apps/website/package.json ./apps/website/
COPY apps/trading-web/package.json ./apps/trading-web/
COPY apps/admin/package.json ./apps/admin/
COPY packages ./packages
RUN pnpm install --frozen-lockfile
COPY apps/website ./apps/website
COPY apps/trading-web ./apps/trading-web
COPY apps/admin ./apps/admin
ARG APP=website
ARG PORT=3000
ENV APP_NAME=${APP}
ENV PORT=${PORT}
ARG NEXT_PUBLIC_TRADING_URL=http://localhost:3001
ENV NEXT_PUBLIC_TRADING_URL=${NEXT_PUBLIC_TRADING_URL}
RUN pnpm --filter "@qbit/${APP}" build && chown -R node:node /app
USER node
EXPOSE ${PORT}
CMD ["sh","-c","cd /app/apps/${APP_NAME} && exec node node_modules/next/dist/bin/next start -H 0.0.0.0 -p ${PORT}"]
