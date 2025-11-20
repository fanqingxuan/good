#!/bin/bash

set -e

echo "开始打包..."

# 定义变量
BUILD_DIR="build"
APP_NAME="main"

# 清理旧的build目录
if [ -d "$BUILD_DIR" ]; then
    echo "清理旧的build目录..."
    rm -rf "$BUILD_DIR"
fi

# 创建build目录
echo "创建build目录..."
mkdir -p "$BUILD_DIR"

# 编译Go程序 (交叉编译为Linux可执行文件)
echo "编译Go程序 (Linux amd64)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$BUILD_DIR/$APP_NAME" main.go

# 复制manifest目录
echo "复制manifest目录..."
cp -r manifest "$BUILD_DIR/"

# 复制frontend/dist目录
if [ -d "frontend/dist" ]; then
    echo "复制frontend/dist目录..."
    mkdir -p "$BUILD_DIR/frontend"
    cp -r frontend/dist "$BUILD_DIR/frontend/"
else
    echo "警告: frontend/dist目录不存在，跳过前端文件复制"
fi

echo "打包完成！"
echo "输出目录: $BUILD_DIR/"
echo "目录结构:"
ls -lh "$BUILD_DIR/"
