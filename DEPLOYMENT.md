# 部署指南

## 项目概述

本项目是一个完整的产品管理系统，包含：
- 后端：GoFrame + MySQL
- 前端：Vue Element Admin（需单独部署）

## 环境准备

### 系统要求
- 操作系统：Linux/macOS/Windows
- Go：1.23+
- MySQL：5.7+
- Node.js：14+ (前端需要)

### 安装 Go
```bash
# Linux/macOS
wget https://go.dev/dl/go1.23.0.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.23.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### 安装 MySQL
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install mysql-server

# CentOS/RHEL
sudo yum install mysql-server

# macOS
brew install mysql
```

## 后端部署

### 1. 获取代码
```bash
cd /opt/apps
git clone <repository-url> product-system
cd product-system
```

### 2. 配置数据库

#### 创建数据库
```bash
mysql -uroot -p
```
```sql
CREATE DATABASE product_management DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'product_user'@'localhost' IDENTIFIED BY 'your_password';
GRANT ALL PRIVILEGES ON product_management.* TO 'product_user'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

#### 导入表结构
```bash
mysql -uproduct_user -p product_management < manifest/sql/schema.sql
```

### 3. 配置应用

编辑 `manifest/config/config.yaml`:
```yaml
server:
  address: ":8000"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"

logger:
  level: "all"
  stdout: true

database:
  default:
    link: "mysql:product_user:your_password@tcp(127.0.0.1:3306)/product_management"
```

### 4. 编译运行

#### 开发环境
```bash
go run main.go
```

#### 生产环境
```bash
# 编译
make build

# 或手动编译
go build -o bin/product-api main.go

# 运行
./bin/product-api
```

### 5. 使用 systemd 管理（Linux）

创建服务文件 `/etc/systemd/system/product-api.service`:
```ini
[Unit]
Description=Product Management API
After=network.target mysql.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/apps/product-system
ExecStart=/opt/apps/product-system/bin/product-api
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

启动服务:
```bash
sudo systemctl daemon-reload
sudo systemctl enable product-api
sudo systemctl start product-api
sudo systemctl status product-api
```

### 6. Nginx 反向代理

编辑 `/etc/nginx/sites-available/product-api`:
```nginx
server {
    listen 80;
    server_name api.example.com;

    location / {
        proxy_pass http://localhost:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

启用配置:
```bash
sudo ln -s /etc/nginx/sites-available/product-api /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

## Docker 部署

### 1. 构建镜像
```bash
# 使用 GoFrame CLI
make image TAG=v1.0.0

# 或手动构建
docker build -t product-api:v1.0.0 -f manifest/docker/Dockerfile .
```

### 2. Docker Compose 部署

创建 `docker-compose.yml`:
```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    container_name: product-mysql
    environment:
      MYSQL_ROOT_PASSWORD: rootpassword
      MYSQL_DATABASE: product_management
      MYSQL_USER: product_user
      MYSQL_PASSWORD: your_password
    ports:
      - "3306:3306"
    volumes:
      - mysql-data:/var/lib/mysql
      - ./manifest/sql/schema.sql:/docker-entrypoint-initdb.d/schema.sql
    networks:
      - product-network

  api:
    image: product-api:v1.0.0
    container_name: product-api
    depends_on:
      - mysql
    ports:
      - "8000:8000"
    environment:
      - DATABASE_LINK=mysql:product_user:your_password@tcp(mysql:3306)/product_management
    networks:
      - product-network
    restart: unless-stopped

volumes:
  mysql-data:

networks:
  product-network:
    driver: bridge
```

启动:
```bash
docker-compose up -d
```

## Kubernetes 部署

### 1. 准备镜像
```bash
# 构建并推送镜像
make image.push TAG=v1.0.0
```

### 2. 部署到 Kubernetes
```bash
# 使用 kustomize
make deploy TAG=v1.0.0

# 或手动部署
kubectl apply -f manifest/deploy/kustomize/base/
```

### 3. 查看状态
```bash
kubectl get pods -n default
kubectl get svc -n default
```

## 数据库备份

### 自动备份脚本
创建 `/opt/scripts/backup-db.sh`:
```bash
#!/bin/bash
BACKUP_DIR="/opt/backups/mysql"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="$BACKUP_DIR/product_management_$DATE.sql"

mkdir -p $BACKUP_DIR

mysqldump -uproduct_user -pyour_password product_management > $BACKUP_FILE

# 压缩
gzip $BACKUP_FILE

# 保留最近7天的备份
find $BACKUP_DIR -name "*.sql.gz" -mtime +7 -delete

echo "Backup completed: $BACKUP_FILE.gz"
```

添加到 crontab:
```bash
chmod +x /opt/scripts/backup-db.sh
crontab -e
# 每天凌晨2点备份
0 2 * * * /opt/scripts/backup-db.sh
```

## 监控和日志

### 查看日志
```bash
# systemd 服务
sudo journalctl -u product-api -f

# Docker
docker logs -f product-api

# 文件日志（如果配置）
tail -f /var/log/product-api/app.log
```

### 健康检查
```bash
# 检查服务状态
curl http://localhost:8000/api.json

# 检查数据库连接
mysql -uproduct_user -p -e "SELECT 1"
```

## 性能优化

### MySQL 优化
```sql
-- 添加索引
ALTER TABLE product ADD INDEX idx_search (name, pinyin, code);
ALTER TABLE order ADD INDEX idx_created_at (created_at);

-- 查看慢查询
SET GLOBAL slow_query_log = 'ON';
SET GLOBAL long_query_time = 2;
```

### 应用优化
- 启用 Go 编译优化：`go build -ldflags="-s -w"`
- 配置连接池大小
- 启用 HTTP 缓存

## 安全建议

1. **数据库安全**
   - 使用强密码
   - 限制远程访问
   - 定期备份

2. **应用安全**
   - 实施 JWT 认证
   - 使用 HTTPS
   - 添加请求频率限制
   - 实施 SQL 注入防护

3. **服务器安全**
   - 配置防火墙
   - 定期更新系统
   - 使用非 root 用户运行服务

## 故障排查

### 常见问题

1. **数据库连接失败**
```bash
# 检查 MySQL 服务
sudo systemctl status mysql

# 检查连接配置
mysql -uproduct_user -p -h127.0.0.1
```

2. **端口被占用**
```bash
# 查看端口占用
lsof -i :8000
netstat -tlnp | grep 8000
```

3. **编译失败**
```bash
# 清理并重新编译
go clean
go mod tidy
go build
```

## 升级指南

### 应用升级
```bash
# 备份数据库
mysqldump -uproduct_user -p product_management > backup.sql

# 拉取新代码
git pull origin main

# 更新依赖
go mod download

# 重新编译
make build

# 重启服务
sudo systemctl restart product-api
```

### 数据库迁移
```bash
# 执行迁移脚本
mysql -uproduct_user -p product_management < migrations/v1.1.0.sql
```

## 联系方式

如有问题，请联系技术支持团队。
