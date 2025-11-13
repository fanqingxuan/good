# 货品管理系统 - 完整部署指南

本文档提供前后端完整的部署步骤。

## 系统架构

```
┌─────────────┐
│   Browser   │
└──────┬──────┘
       │
       ├─── HTTP :80
       │
┌──────▼──────┐
│    Nginx    │  反向代理
└──────┬──────┘
       │
       ├─── /           → Frontend (Vue)
       ├─── /api       → Backend (GoFrame)
       │
┌──────▼──────┐    ┌─────────┐
│   Backend   │───→│  MySQL  │
│  :8000      │    │  :3306  │
└─────────────┘    └─────────┘
```

## 环境准备

### 服务器要求
- **操作系统**: Ubuntu 20.04 LTS 或 CentOS 7+
- **CPU**: 2 核心以上
- **内存**: 4GB 以上
- **硬盘**: 20GB 以上

### 软件要求
- Go 1.23+
- Node.js 14+
- MySQL 5.7+
- Nginx 1.18+

## 一、数据库部署

### 1. 安装 MySQL

```bash
# Ubuntu
sudo apt update
sudo apt install mysql-server

# CentOS
sudo yum install mysql-server
```

### 2. 配置 MySQL

```bash
# 启动 MySQL
sudo systemctl start mysql
sudo systemctl enable mysql

# 安全配置
sudo mysql_secure_installation
```

### 3. 创建数据库和用户

```bash
mysql -uroot -p
```

```sql
CREATE DATABASE product_management DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'product_user'@'localhost' IDENTIFIED BY 'YourStrongPassword123!';
GRANT ALL PRIVILEGES ON product_management.* TO 'product_user'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

### 4. 导入数据库结构

```bash
cd /opt/product-system
mysql -uproduct_user -p product_management < manifest/sql/schema.sql
```

## 二、后端部署

### 1. 部署代码

```bash
# 创建部署目录
sudo mkdir -p /opt/product-system
cd /opt/product-system

# 上传代码或克隆仓库
# git clone <your-repo-url> .

# 或使用 scp 上传
# scp -r ./good/* user@server:/opt/product-system/
```

### 2. 配置应用

编辑 `/opt/product-system/manifest/config/config.yaml`:

```yaml
server:
  address: ":8000"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"

logger:
  level: "all"
  stdout: true
  path: "/var/log/product-system"

database:
  default:
    link: "mysql:product_user:YourStrongPassword123!@tcp(127.0.0.1:3306)/product_management"
    maxIdle: 10
    maxOpen: 100
    maxLifetime: 30s
```

### 3. 编译后端

```bash
cd /opt/product-system

# 安装依赖
go mod download

# 编译
go build -o bin/product-api main.go

# 或使用 make
make build
```

### 4. 创建 systemd 服务

创建 `/etc/systemd/system/product-api.service`:

```ini
[Unit]
Description=Product Management API Service
After=network.target mysql.service
Wants=mysql.service

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=/opt/product-system
ExecStart=/opt/product-system/bin/product-api
Restart=on-failure
RestartSec=5s
StandardOutput=append:/var/log/product-system/api.log
StandardError=append:/var/log/product-system/api-error.log

# 环境变量
Environment="GF_GERROR_BRIEF=true"

[Install]
WantedBy=multi-user.target
```

### 5. 启动服务

```bash
# 创建日志目录
sudo mkdir -p /var/log/product-system
sudo chown www-data:www-data /var/log/product-system

# 设置权限
sudo chown -R www-data:www-data /opt/product-system

# 重载 systemd
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start product-api
sudo systemctl enable product-api

# 查看状态
sudo systemctl status product-api

# 查看日志
sudo journalctl -u product-api -f
```

## 三、前端部署

### 1. 安装 Node.js

```bash
# Ubuntu - 使用 NodeSource 仓库
curl -fsSL https://deb.nodesource.com/setup_14.x | sudo -E bash -
sudo apt-get install -y nodejs

# CentOS
curl -fsSL https://rpm.nodesource.com/setup_14.x | sudo bash -
sudo yum install -y nodejs
```

### 2. 构建前端

```bash
cd /opt/product-system/frontend

# 安装依赖
npm install

# 修改生产环境 API 地址（如需要）
# 编辑 .env.production
echo "VUE_APP_BASE_API = /api/v1" > .env.production

# 构建
npm run build
```

构建完成后，产物在 `dist/` 目录。

### 3. 部署到 Nginx

```bash
# 复制构建产物
sudo mkdir -p /var/www/html/product-management
sudo cp -r dist/* /var/www/html/product-management/
```

## 四、Nginx 配置

### 1. 安装 Nginx

```bash
# Ubuntu
sudo apt install nginx

# CentOS
sudo yum install nginx
```

### 2. 配置站点

创建 `/etc/nginx/sites-available/product-management`:

```nginx
server {
    listen 80;
    server_name your-domain.com;  # 修改为你的域名

    # 日志配置
    access_log /var/log/nginx/product-management-access.log;
    error_log /var/log/nginx/product-management-error.log;

    # 前端静态文件
    location / {
        root /var/www/html/product-management;
        index index.html;
        try_files $uri $uri/ /index.html;
    }

    # 后端 API 代理
    location /api {
        proxy_pass http://127.0.0.1:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # 超时设置
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }

    # Swagger 文档（可选，生产环境建议关闭）
    location /swagger {
        proxy_pass http://127.0.0.1:8000;
        proxy_set_header Host $host;
    }

    # Gzip 压缩
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;
}
```

### 3. 启用配置

```bash
# Ubuntu
sudo ln -s /etc/nginx/sites-available/product-management /etc/nginx/sites-enabled/

# 测试配置
sudo nginx -t

# 重启 Nginx
sudo systemctl restart nginx
sudo systemctl enable nginx
```

## 五、HTTPS 配置（推荐）

### 使用 Let's Encrypt

```bash
# 安装 Certbot
sudo apt install certbot python3-certbot-nginx

# 获取证书并自动配置
sudo certbot --nginx -d your-domain.com

# 自动续期测试
sudo certbot renew --dry-run
```

Certbot 会自动修改 Nginx 配置，添加 SSL 证书。

## 六、防火墙配置

### UFW (Ubuntu)

```bash
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw enable
sudo ufw status
```

### Firewalld (CentOS)

```bash
sudo firewall-cmd --permanent --add-service=http
sudo firewall-cmd --permanent --add-service=https
sudo firewall-cmd --reload
sudo firewall-cmd --list-all
```

## 七、数据库备份

### 创建备份脚本

创建 `/opt/scripts/backup-database.sh`:

```bash
#!/bin/bash

BACKUP_DIR="/opt/backups/mysql"
DATE=$(date +%Y%m%d_%H%M%S)
DB_NAME="product_management"
DB_USER="product_user"
DB_PASS="YourStrongPassword123!"

# 创建备份目录
mkdir -p $BACKUP_DIR

# 备份数据库
mysqldump -u$DB_USER -p$DB_PASS $DB_NAME | gzip > $BACKUP_DIR/${DB_NAME}_${DATE}.sql.gz

# 保留最近 7 天的备份
find $BACKUP_DIR -name "${DB_NAME}_*.sql.gz" -mtime +7 -delete

echo "数据库备份完成: ${DB_NAME}_${DATE}.sql.gz"
```

### 设置定时任务

```bash
chmod +x /opt/scripts/backup-database.sh

# 添加到 crontab
crontab -e

# 每天凌晨 2 点备份
0 2 * * * /opt/scripts/backup-database.sh >> /var/log/backup.log 2>&1
```

## 八、监控和日志

### 1. 查看后端日志

```bash
# systemd 日志
sudo journalctl -u product-api -f

# 应用日志
tail -f /var/log/product-system/api.log
tail -f /var/log/product-system/api-error.log
```

### 2. 查看 Nginx 日志

```bash
tail -f /var/log/nginx/product-management-access.log
tail -f /var/log/nginx/product-management-error.log
```

### 3. 监控服务状态

```bash
# 检查后端服务
sudo systemctl status product-api

# 检查 Nginx
sudo systemctl status nginx

# 检查 MySQL
sudo systemctl status mysql

# 检查端口监听
sudo netstat -tlnp | grep -E ':(80|443|8000|3306)'
```

## 九、性能优化

### 1. MySQL 优化

编辑 `/etc/mysql/mysql.conf.d/mysqld.cnf`:

```ini
[mysqld]
# 连接池
max_connections = 500

# 缓存
innodb_buffer_pool_size = 1G
query_cache_size = 64M
query_cache_type = 1

# 日志
slow_query_log = 1
slow_query_log_file = /var/log/mysql/slow-query.log
long_query_time = 2
```

重启 MySQL:

```bash
sudo systemctl restart mysql
```

### 2. Nginx 优化

在 nginx 配置中添加:

```nginx
# worker 进程数
worker_processes auto;

# 连接数
events {
    worker_connections 4096;
}

http {
    # 开启 Gzip
    gzip on;
    gzip_vary on;
    gzip_proxied any;
    gzip_comp_level 6;

    # 缓存
    proxy_cache_path /var/cache/nginx levels=1:2 keys_zone=my_cache:10m max_size=1g inactive=60m;

    # 限流
    limit_req_zone $binary_remote_addr zone=one:10m rate=10r/s;
}
```

### 3. 后端优化

在配置文件中调整数据库连接池:

```yaml
database:
  default:
    maxIdle: 20
    maxOpen: 100
    maxLifetime: 3600s
```

## 十、故障排查

### 问题 1: 后端无法启动

```bash
# 检查端口占用
sudo lsof -i :8000

# 检查配置文件
cat /opt/product-system/manifest/config/config.yaml

# 检查数据库连接
mysql -uproduct_user -p -h127.0.0.1 product_management
```

### 问题 2: 前端 404

```bash
# 检查 Nginx 配置
sudo nginx -t

# 检查文件权限
ls -la /var/www/html/product-management/

# 查看 Nginx 错误日志
tail -100 /var/log/nginx/product-management-error.log
```

### 问题 3: API 请求失败

```bash
# 检查后端日志
sudo journalctl -u product-api -n 100

# 测试 API
curl http://localhost:8000/api/v1/category/list?page=1&size=10

# 检查防火墙
sudo ufw status
```

## 十一、升级部署

### 后端升级

```bash
# 备份当前版本
sudo cp /opt/product-system/bin/product-api /opt/product-system/bin/product-api.bak

# 上传新代码
# ...

# 编译新版本
cd /opt/product-system
go build -o bin/product-api main.go

# 重启服务
sudo systemctl restart product-api

# 验证
sudo systemctl status product-api
```

### 前端升级

```bash
# 备份当前版本
sudo cp -r /var/www/html/product-management /var/www/html/product-management.bak

# 构建新版本
cd /opt/product-system/frontend
npm run build

# 部署
sudo cp -r dist/* /var/www/html/product-management/

# 清除浏览器缓存或使用版本号
```

## 十二、安全加固

### 1. 修改默认密码

```bash
# MySQL root 密码
mysqladmin -u root -p password 'NewStrongPassword'

# 应用数据库密码
# 修改 manifest/config/config.yaml
```

### 2. 限制 SSH 访问

编辑 `/etc/ssh/sshd_config`:

```
PermitRootLogin no
PasswordAuthentication no  # 使用密钥登录
Port 2222  # 修改默认端口
```

### 3. 配置 fail2ban

```bash
sudo apt install fail2ban

# 配置规则
sudo vi /etc/fail2ban/jail.local
```

### 4. 定期更新系统

```bash
# Ubuntu
sudo apt update && sudo apt upgrade

# CentOS
sudo yum update
```

## 联系支持

如遇问题，请检查日志文件或联系技术支持团队。
