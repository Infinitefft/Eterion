# 第一阶段：安装依赖，编译前端
FROM node:22-bookworm-slim AS build

WORKDIR /app

RUN npm install -g pnpm@10.20.0

COPY apps/web/package.json apps/web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY apps/web/ ./

ENV VITE_IM_WS_URL=/api/chat/ws

RUN pnpm build

# 第二阶段：用 Nginx 提供前端静态文件和 API 转发
FROM nginx:stable-alpine

COPY --from=build /app/dist /usr/share/nginx/html
COPY apps/web/nginx.conf /etc/nginx/conf.d/default.conf