#!/bin/bash

# 遇到错误立即退出
set -e

echo "================================================================"
echo "  WeKnora Docker 镜像交互式构建与发布脚本 (支持阿里云 ACR)"
echo "================================================================"
echo ""

# 1. 收集交互式用户输入
read -p "1. 请输入 Registry 公网地址 (如 crpi-xxx.cn-chengdu.personal.cr.aliyuncs.com): " REGISTRY_URL
read -p "2. 请输入命名空间 (如 bushrose): " NAMESPACE
read -p "3. 请输入本次构建的镜像版本号 (如 v1, latest): " VERSION
read -p "4. 请输入 Docker 登录用户名 (如 5123*****@qq.com): " DOCKER_USERNAME

echo ""
echo "即将登录 Docker Registry: $REGISTRY_URL"
echo "请在提示时输入访问凭证密码 (注意: 输入时屏幕不会显示任何字符，输入完直接回车即可):"
# Docker login 原生支持交互式输入密码，这样最安全
docker login --username="$DOCKER_USERNAME" "$REGISTRY_URL"

# 定义镜像仓库名称 (对应在阿里云控制台创建的4个仓库名)
APP_REPO="weknora-app"
UI_REPO="weknora-ui"
DOCREADER_REPO="weknora-docreader"
SANDBOX_REPO="weknora-sandbox"

# 自动拼接完整的远端目标地址
APP_TARGET="${REGISTRY_URL}/${NAMESPACE}/${APP_REPO}:${VERSION}"
UI_TARGET="${REGISTRY_URL}/${NAMESPACE}/${UI_REPO}:${VERSION}"
DOCREADER_TARGET="${REGISTRY_URL}/${NAMESPACE}/${DOCREADER_REPO}:${VERSION}"
SANDBOX_TARGET="${REGISTRY_URL}/${NAMESPACE}/${SANDBOX_REPO}:${VERSION}"

echo ""
echo "================================================================"
echo "  开始构建本地镜像 (架构: linux/amd64)"
echo "================================================================"

# 前端需要先编译静态资源
echo ">>> [1/4] 正在编译前端静态资源并构建 UI 镜像..."
echo "目标地址: $UI_TARGET"
cd frontend
npm install
npm run build
cd ..
# 直接使用目标地址作为 tag 进行构建
docker build --platform linux/amd64 -t "$UI_TARGET" -f frontend/Dockerfile ./frontend

echo ""
echo ">>> [2/4] 正在构建后端 App 镜像..."
echo "目标地址: $APP_TARGET"
docker build --platform linux/amd64 -t "$APP_TARGET" -f docker/Dockerfile.app .

echo ""
echo ">>> [3/4] 正在构建 Docreader 镜像..."
echo "目标地址: $DOCREADER_TARGET"
docker build --platform linux/amd64 -t "$DOCREADER_TARGET" -f docker/Dockerfile.docreader .

echo ""
echo ">>> [4/4] 正在构建 Sandbox 镜像..."
echo "目标地址: $SANDBOX_TARGET"
docker build --platform linux/amd64 -t "$SANDBOX_TARGET" -f docker/Dockerfile.sandbox .

echo ""
echo "================================================================"
echo "  构建完成，开始推送到 Registry"
echo "================================================================"

echo ">>> 推送 UI 镜像..."
docker push "$UI_TARGET"

echo ">>> 推送 App 镜像..."
docker push "$APP_TARGET"

echo ">>> 推送 Docreader 镜像..."
docker push "$DOCREADER_TARGET"

echo ">>> 推送 Sandbox 镜像..."
docker push "$SANDBOX_TARGET"

echo ""
echo "================================================================"
echo "  发布成功！🎉"
echo "================================================================"
echo "请在生产服务器的 docker-compose.yml 中将镜像修改为以下地址："
echo ""
echo "  frontend:"
echo "    image: $UI_TARGET"
echo ""
echo "  app:"
echo "    image: $APP_TARGET"
echo "    environment:"
echo "      - WEKNORA_SANDBOX_DOCKER_IMAGE=$SANDBOX_TARGET"
echo ""
echo "  docreader:"
echo "    image: $DOCREADER_TARGET"
echo ""
echo "  sandbox:"
echo "    image: $SANDBOX_TARGET"
echo ""
echo "修改完成后，在服务器执行: docker-compose up -d"
echo "================================================================"
