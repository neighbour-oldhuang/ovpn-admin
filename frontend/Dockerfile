# 构建阶段
FROM docker.io/node:18-alpine AS builder

WORKDIR /app

# 复制 package 文件
COPY package*.json ./

# 安装依赖
RUN npm ci

# 复制源代码
COPY . .

# 构建
RUN npm run build

# 运行阶段
FROM cir-p-main.erp.cn/common/nginx:1.25.1

# 复制构建产物到正确路径
COPY dist /data/app

# 暴露端口
EXPOSE 8080
