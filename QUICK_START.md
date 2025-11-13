# 快速启动指南

本文档提供最快速的方式启动产品管理系统。

## 前置条件检查

在开始之前，请确保已安装：

```bash
# 检查 Go 版本
go version  # 需要 1.23+

# 检查 Node.js 版本
node -v     # 需要 14+
npm -v      # 需要 6+

# 检查 MySQL 版本
mysql --version  # 需要 5.7+
```

## 一、数据库准备（5分钟）

### 1. 启动 MySQL

```bash
# macOS
brew services start mysql

# Linux
sudo systemctl start mysql

# Windows
# 通过服务管理器启动 MySQL 服务
```

### 2. 创建数据库和用户

```bash
# 登录 MySQL
mysql -uroot -p
```

执行以下 SQL：

```sql
-- 创建数据库
CREATE DATABASE product_management DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 创建用户（可选，也可以使用 root）
CREATE USER 'product_user'@'localhost' IDENTIFIED BY '12345678';
GRANT ALL PRIVILEGES ON product_management.* TO 'product_user'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

### 3. 导入表结构

```bash
cd /Users/json/code/go_project/good
mysql -uroot -p12345678 product_management < manifest/sql/schema.sql
```

> 注意：将 `-p12345678` 替换为你的 MySQL 密码

### 4. 创建管理员账号

```sql
mysql -uroot -p12345678 product_management

-- 插入管理员账号（密码: admin123）
INSERT INTO `user` (`username`, `password`, `real_name`, `status`, `created_at`)
VALUES ('admin', '0192023a7bbd73250516f069df18b500', '系统管理员', 1, NOW());
EXIT;
```

## 二、后端启动（2分钟）

### 1. 安装 MySQL 驱动

项目已经配置好 MySQL 驱动，只需下载依赖：

```bash
cd /Users/json/code/go_project/good

# 下载依赖
go mod download
```

### 2. 配置数据库连接

编辑 `manifest/config/config.yaml`：

```yaml
database:
  default:
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/product_management"
```

> 注意：修改为你的数据库用户名和密码

同时编辑 `hack/config.yaml`（用于代码生成）：

```yaml
gfcli:
  gen:
    dao:
      - link: "mysql:root:12345678@tcp(127.0.0.1:3306)/product_management"
```

### 3. 安装依赖并运行

```bash
cd /Users/json/code/go_project/good

# 安装依赖（首次运行，包含 MySQL 驱动）
go mod download

# 运行后端
go run main.go
```

看到以下输出表示启动成功：

```
SERVER  | OpenAPI Specification is disabled
SERVER  | pid[xxxxx]: http server started listening on [:8000]
```

### 4. 验证后端

打开浏览器访问：
- Swagger API 文档: http://localhost:8000/swagger
- API JSON: http://localhost:8000/api.json

## 三、前端启动（3分钟）

### 1. 安装依赖

```bash
cd /Users/json/code/go_project/good/frontend

# 安装依赖（首次运行，需要几分钟）
npm install
```

如果 npm 安装很慢，可以使用国内镜像：

```bash
# 使用淘宝镜像
npm install --registry=https://registry.npmmirror.com
```

### 2. 启动前端开发服务器

```bash
npm run dev
```

看到以下输出表示启动成功：

```
App running at:
- Local:   http://localhost:9527/
- Network: http://192.168.x.x:9527/
```

### 3. 访问系统

打开浏览器访问: http://localhost:9527

**默认登录账号**:
- 用户名: `admin`
- 密码: `admin123`

## 四、验证功能

### 1. 登录系统

使用默认账号登录

### 2. 测试基础功能

按以下顺序测试：

1. **分类管理**
   - 创建分类: "电子产品"
   - 查看分类列表

2. **单位管理**（如需要，可在产品管理页面添加）
   - 创建单位: "台"、"个"

3. **产品管理**
   - 创建产品:
     - 名称: "联想笔记本电脑"
     - 编号: "P001"
     - 分类: "电子产品"
     - 单位: "台"
     - 价格: 5999
   - 测试搜索功能（输入"笔记本"或拼音"BJBDN"）

4. **订单管理**
   - 创建订单（选择刚才创建的产品）
   - 查看订单详情
   - 测试废弃订单

5. **用户管理**
   - 创建新用户
   - 修改密码
   - 启用/禁用用户

## 五、常见问题

### 问题 1: 后端启动失败

**错误**: `Error 1045: Access denied`

**解决**:
```bash
# 检查数据库连接配置
cat manifest/config/config.yaml

# 测试数据库连接
mysql -uroot -p12345678 -h127.0.0.1 product_management
```

### 问题 2: 前端安装依赖失败

**错误**: `npm ERR! network timeout`

**解决**:
```bash
# 使用淘宝镜像
npm config set registry https://registry.npmmirror.com

# 重新安装
rm -rf node_modules package-lock.json
npm install
```

### 问题 3: 前端访问后端 API 失败

**错误**: `Network Error` 或 `CORS error`

**解决**:
1. 确保后端已启动（http://localhost:8000）
2. 检查 `frontend/vue.config.js` 中的代理配置
3. 清除浏览器缓存后刷新

### 问题 4: 登录提示用户名或密码错误

**解决**:
```bash
# 重新插入管理员账号
mysql -uroot -p product_management

DELETE FROM user WHERE username='admin';
INSERT INTO `user` (`username`, `password`, `real_name`, `status`, `created_at`)
VALUES ('admin', '0192023a7bbd73250516f069df18b500', '系统管理员', 1, NOW());
```

### 问题 5: 端口被占用

**错误**: `bind: address already in use`

**解决**:
```bash
# 查看占用端口的进程
# 后端端口 8000
lsof -i :8000
# 前端端口 9527
lsof -i :9527

# 杀死进程
kill -9 <PID>
```

## 六、开发工具推荐

### VS Code 推荐插件

**后端开发**:
- Go
- Go Test Explorer

**前端开发**:
- Vetur (Vue 语法高亮)
- ESLint
- Prettier

**通用**:
- GitLens
- REST Client (测试 API)

### REST Client 示例

创建 `test.http` 文件测试 API：

```http
### 登录
POST http://localhost:8000/api/v1/user/login
Content-Type: application/json

{
  "username": "admin",
  "password": "admin123"
}

### 获取分类列表
GET http://localhost:8000/api/v1/category/list?page=1&size=10
Authorization: Bearer your-token-here
```

## 七、下一步

系统启动成功后，你可以：

1. **阅读文档**
   - API 文档: `README_API.md`
   - 部署指南: `DEPLOYMENT.md`
   - 开发指南: `CLAUDE.md`

2. **查看示例**
   - API 使用示例: `API_EXAMPLES.md`
   - 测试用例: 在 Swagger UI 中测试

3. **开始开发**
   - 修改代码
   - 添加新功能
   - 自定义样式

## 八、停止服务

### 停止后端

在后端终端按 `Ctrl + C`

### 停止前端

在前端终端按 `Ctrl + C`

### 停止 MySQL

```bash
# macOS
brew services stop mysql

# Linux
sudo systemctl stop mysql
```

## 九、快速命令总结

```bash
# === 后端 ===
# 启动
cd /Users/json/code/go_project/good && go run main.go

# 构建
make build

# === 前端 ===
# 启动
cd /Users/json/code/go_project/good/frontend && npm run dev

# 构建
npm run build

# === 数据库 ===
# 导入
mysql -uroot -p product_management < manifest/sql/schema.sql

# 备份
mysqldump -uroot -p product_management > backup.sql
```

## 联系支持

如遇到其他问题：
1. 查看日志输出
2. 检查浏览器控制台
3. 参考文档目录中的详细文档

祝开发顺利！🎉
