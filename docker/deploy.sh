#!/usr/bin/env bash
set -euo pipefail

revision="${1:?请提供需要部署的 Git 提交号}"

cd /home/ubuntu/tecum

# 获取代码，并切换到本次流水线对应的提交。
git fetch origin main
if [[ "$(git rev-parse origin/main)" != "$revision" ]]; then
    printf 'Refusing to deploy an outdated commit: %s\n' "$revision" >&2
    exit 1
fi
git checkout --detach "$revision"

# 所有应用镜像都使用同一个提交号，避免 latest 被其他构建覆盖。
compose() {
    sudo -n env IMAGE_TAG="$revision" /usr/bin/docker compose \
        --env-file .env.deploy \
        -f compose.deploy.yaml \
        "$@"
}

# 先下载镜像、检查 Nginx，再执行可能改变数据库的操作。
compose pull agent api web
compose run --rm --no-deps web nginx -t

# 只执行尚未应用的数据库迁移。
compose run --rm --no-deps api sh -c \
    'GOOSE_DRIVER=postgres GOOSE_DBSTRING="$DATABASE_URL" goose -dir /app/migrations up'

# Agent 就绪后再更新 API，因为 API 启动时需要读取 Agent 的模型目录。
compose up -d --no-build --no-deps --wait --wait-timeout 90 agent
compose up -d --no-build --no-deps --wait --wait-timeout 90 api

# 重新创建 Nginx，同时重新解析 API 容器地址。
compose up -d --no-build --no-deps --force-recreate web

# 验证公开 HTTPS 入口到 API、数据库的链路。
curl --fail --silent --show-error \
    --retry 5 \
    --retry-connrefused \
    --retry-delay 2 \
    --max-time 10 \
    https://tecum.bytesync.cn/healthz

printf '\nDeployed commit: %s\n' "$revision"
