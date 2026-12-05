# 第一阶段：安装依赖，编译 TypeScript
FROM node:22-bookworm-slim AS build

WORKDIR /app

RUN npm install -g pnpm@10.20.0

COPY agent/package.json agent/pnpm-lock.yaml ./
COPY agent/patches ./patches
RUN pnpm install --frozen-lockfile

COPY agent/tsconfig.json ./
COPY agent/src ./src

RUN pnpm build
RUN pnpm prune --prod

# 第二阶段：运行编译后的 Agent
FROM node:22-bookworm-slim

WORKDIR /app

ENV NODE_ENV=production

COPY --from=build --chown=node:node /app/package.json ./
COPY --from=build --chown=node:node /app/node_modules ./node_modules
COPY --from=build --chown=node:node /app/dist ./dist

USER node

EXPOSE 8001

CMD ["node", "dist/index.js"]