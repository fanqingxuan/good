# 创建管理员账号指南

## 问题

登录时提示"用户名或密码错误"，是因为数据库中还没有管理员账号。

## 解决方案

### 方法一：使用 SQL 脚本（推荐）

```bash
# 登录 MySQL
mysql -uroot -p

# 选择数据库
USE product_management;

# 删除可能存在的 admin 用户
DELETE FROM `user` WHERE username = 'admin';

# 插入管理员账号（密码: admin123）
INSERT INTO `user` (`username`, `password`, `real_name`, `phone`, `status`, `created_at`, `updated_at`)
VALUES ('admin', '0192023a7bbd73250516f069df18b500', '系统管理员', '13800138000', 1, NOW(), NOW());

# 查看插入结果
SELECT id, username, real_name, phone, status FROM `user` WHERE username = 'admin';

# 退出
EXIT;
```

### 方法二：执行 SQL 文件

```bash
# 如果知道 MySQL root 密码
mysql -uroot -p product_management < manifest/sql/insert_admin.sql

# 或者使用其他用户
mysql -u你的用户名 -p product_management < manifest/sql/insert_admin.sql
```

### 方法三：使用 MySQL 客户端工具

如果使用 MySQL Workbench、Navicat 等工具：

1. 连接到数据库 `product_management`
2. 打开 `manifest/sql/insert_admin.sql` 文件
3. 执行 SQL 语句

## 默认账号信息

创建成功后，可以使用以下账号登录：

- **用户名**: `admin`
- **密码**: `admin123`
- **姓名**: 系统管理员
- **手机**: 13800138000

## 验证

### 1. 在数据库中验证

```sql
mysql -uroot -p

USE product_management;

SELECT * FROM user WHERE username = 'admin';
```

应该看到类似输出：
```
+----+----------+----------------------------------+--------------+-------------+--------+---------------------+---------------------+
| id | username | password                         | real_name    | phone       | status | created_at          | updated_at          |
+----+----------+----------------------------------+--------------+-------------+--------+---------------------+---------------------+
|  1 | admin    | 0192023a7bbd73250516f069df18b500 | 系统管理员   | 13800138000 |      1 | 2025-01-03 14:00:00 | 2025-01-03 14:00:00 |
+----+----------+----------------------------------+--------------+-------------+--------+---------------------+---------------------+
```

### 2. 测试登录

访问前端：http://localhost:9527

输入：
- 用户名: `admin`
- 密码: `admin123`

## 密码加密说明

系统使用 **MD5** 加密密码（仅用于演示，生产环境建议使用 bcrypt）

- 原始密码: `admin123`
- MD5 加密: `0192023a7bbd73250516f069df18b500`

### 如何创建新密码

使用命令行生成 MD5：

```bash
# Linux/macOS
echo -n "你的密码" | md5sum

# macOS (另一种方式)
echo -n "你的密码" | md5

# 在线工具
# 访问 https://www.md5hashgenerator.com/
```

然后将生成的 MD5 值插入数据库：

```sql
INSERT INTO `user` (`username`, `password`, `real_name`, `status`, `created_at`)
VALUES ('newuser', 'MD5加密后的密码', '新用户', 1, NOW());
```

## 常见问题

### Q1: 执行 SQL 后仍然无法登录

**检查清单**：

1. 确认数据已插入
   ```sql
   SELECT * FROM user;
   ```

2. 确认密码正确
   ```sql
   SELECT username, password FROM user WHERE username = 'admin';
   -- 密码应该是: 0192023a7bbd73250516f069df18b500
   ```

3. 确认状态为启用
   ```sql
   SELECT username, status FROM user WHERE username = 'admin';
   -- status 应该是 1
   ```

4. 查看后端日志
   ```bash
   # 查看后端终端输出，看是否有错误信息
   ```

### Q2: 忘记修改了密码

重置 admin 密码为 admin123：

```sql
UPDATE `user`
SET `password` = '0192023a7bbd73250516f069df18b500'
WHERE username = 'admin';
```

### Q3: 想创建其他测试账号

```sql
-- 创建测试用户（用户名: test, 密码: test123）
INSERT INTO `user` (`username`, `password`, `real_name`, `phone`, `status`, `created_at`)
VALUES ('test', 'cc03e747a6afbbcbf8be7668acfebee5', '测试用户', '13900139000', 1, NOW());
```

密码对照表：
- `admin123` → `0192023a7bbd73250516f069df18b500`
- `test123` → `cc03e747a6afbbcbf8be7668acfebee5`
- `123456` → `e10adc3949ba59abbe56e057f20f883e`

## 快速执行（复制粘贴）

如果你可以连接到 MySQL，直接复制以下命令：

```bash
mysql -uroot -p -e "
USE product_management;
DELETE FROM user WHERE username = 'admin';
INSERT INTO user (username, password, real_name, phone, status, created_at, updated_at)
VALUES ('admin', '0192023a7bbd73250516f069df18b500', '系统管理员', '13800138000', 1, NOW(), NOW());
SELECT id, username, real_name, status FROM user WHERE username = 'admin';
"
```

## 安全建议

⚠️ **生产环境注意事项**：

1. **不要使用 MD5** - MD5 已不安全，建议使用 bcrypt
2. **修改默认密码** - 部署后立即修改 admin 密码
3. **强密码策略** - 使用包含大小写、数字、符号的强密码
4. **定期更换** - 定期更换管理员密码
5. **限制访问** - 通过防火墙限制管理后台访问

## 下一步

创建管理员账号后：

1. 登录系统
2. 在用户管理中创建其他用户
3. 修改 admin 密码
4. 开始使用系统功能

如有问题，请查看后端日志或联系技术支持。
