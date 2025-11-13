# 产品管理系统 API 后端

基于 GoFrame v2 开发的产品管理系统后端 API，配合 Vue Element Admin 前端使用。

## 功能模块

### 1. 基础档案管理

#### 分类管理
- ✅ 分类列表（分页）
- ✅ 分类详情
- ✅ 新增分类
- ✅ 修改分类
- ✅ 删除分类（带使用验证）

#### 产品管理
- ✅ 产品列表（支持名称/首字母/编号模糊搜索）
- ✅ 产品详情（含自定义属性）
- ✅ 新增产品（自动生成拼音首字母）
- ✅ 修改产品
- ✅ 删除产品（软删除）
- ✅ 自定义属性支持

#### 单位管理
- ✅ 单位列表
- ✅ 新增单位
- ✅ 修改单位
- ✅ 删除单位

#### 分类自定义属性
- ✅ 属性列表（按分类）
- ✅ 新增属性
- ✅ 修改属性
- ✅ 删除属性
- ✅ 支持多种属性类型：单行文本、多行文本、单选框、下拉框、日期、时间、日期时间、数值

### 2. 订单管理

- ✅ 订单列表（支持多条件搜索）
- ✅ 订单详情（含订单项）
- ✅ 新增订单（自动生成单号：CK+年月日时分秒+3位序号）
- ✅ 修改订单
- ✅ 废弃订单
- ✅ 订单项自动计算工时合计

### 3. 用户管理

- ✅ 用户登录（返回 token）
- ✅ 用户列表（支持搜索）
- ✅ 新增用户
- ✅ 修改用户信息
- ✅ 修改密码
- ✅ 禁用/启用用户

## 快速开始

### 环境要求

- Go 1.23+
- MySQL 5.7+
- GoFrame CLI (自动安装)

### 安装步骤

1. **克隆项目**
```bash
cd /path/to/project
```

2. **配置数据库**

编辑 `manifest/config/config.yaml` 和 `hack/config.yaml`，修改数据库连接信息：
```yaml
database:
  default:
    link: "mysql:root:password@tcp(127.0.0.1:3306)/dbname"
```

3. **导入数据库**
```bash
mysql -uroot -p < manifest/sql/schema.sql
```

4. **安装依赖**
```bash
go mod download
```

5. **运行项目**
```bash
# 直接运行
go run main.go

# 或者编译后运行
make build
./bin/main
```

6. **访问 API 文档**

打开浏览器访问：http://localhost:8000/swagger

## API 接口

所有接口统一前缀：`/api/v1/`

### 用户接口
- `POST /user/login` - 用户登录
- `GET /user/list` - 用户列表
- `POST /user/create` - 创建用户
- `POST /user/update` - 更新用户
- `POST /user/change-password` - 修改密码
- `POST /user/toggle-status` - 禁用/启用

### 分类接口
- `GET /category/list` - 分类列表
- `GET /category/detail` - 分类详情
- `POST /category/create` - 创建分类
- `POST /category/update` - 更新分类
- `POST /category/delete` - 删除分类

### 产品接口
- `GET /product/list` - 产品列表
- `GET /product/detail` - 产品详情
- `POST /product/create` - 创建产品
- `POST /product/update` - 更新产品
- `POST /product/delete` - 删除产品

### 单位接口
- `GET /unit/list` - 单位列表
- `POST /unit/create` - 创建单位
- `POST /unit/update` - 更新单位
- `POST /unit/delete` - 删除单位

### 自定义属性接口
- `GET /custom-attr/list` - 属性列表
- `POST /custom-attr/create` - 创建属性
- `POST /custom-attr/update` - 更新属性
- `POST /custom-attr/delete` - 删除属性

### 订单接口
- `GET /order/list` - 订单列表
- `GET /order/detail` - 订单详情
- `POST /order/create` - 创建订单
- `POST /order/update` - 更新订单
- `POST /order/abandon` - 废弃订单

## 项目结构

```
.
├── api/                      # API 定义层
│   ├── category/            # 分类 API
│   ├── product/             # 产品 API
│   ├── unit/                # 单位 API
│   ├── customattr/          # 自定义属性 API
│   ├── order/               # 订单 API
│   └── user/                # 用户 API
├── internal/
│   ├── cmd/                 # 命令入口
│   ├── controller/          # 控制器实现
│   │   ├── category/
│   │   ├── product/
│   │   ├── unit/
│   │   ├── customattr/
│   │   ├── order/
│   │   └── user/
│   └── util/
│       └── pinyin/          # 拼音工具
├── manifest/
│   ├── config/              # 配置文件
│   └── sql/                 # 数据库脚本
│       └── schema.sql
├── main.go                  # 程序入口
└── README.md
```

## 核心特性

### 1. 拼音搜索
产品创建时自动生成拼音首字母，支持中文名称模糊搜索。

### 2. 订单号自动生成
格式：`CK20250103120543001`
- CK：固定前缀
- 20250103120543：年月日时分秒
- 001：3位自增序号

### 3. 分类删除校验
删除分类前检查是否有产品使用，如有则不允许删除。

### 4. 自定义属性
支持为每个分类定义不同的自定义属性，产品可填写对应属性值。

### 5. 软删除
所有实体使用状态字段标记删除，保留历史数据。

## 开发说明

### 添加新接口

1. 在 `api/xxx/v1/` 下定义请求响应结构体
2. 在 `internal/controller/xxx/` 下实现控制器
3. 在 `internal/cmd/cmd.go` 注册路由
4. 运行 `make ctrl` 生成接口定义（可选）

### 数据库变更

1. 修改 `manifest/sql/schema.sql`
2. 手动执行 SQL 或使用迁移工具
3. 运行 `make dao` 重新生成 DAO（如果使用）

## 注意事项

1. **模块名称不一致**：go.mod 中模块名为 `good`，但代码中使用 `demo`，保持使用 `demo` 导入
2. **密码加密**：当前使用 MD5（简化实现），生产环境建议使用 bcrypt
3. **认证方式**：当前使用 GUID token，生产环境建议实现 JWT
4. **用户上下文**：订单操作中用户 ID 临时硬编码，需要从 JWT token 中提取

## 技术栈

- **框架**: GoFrame v2.9.5
- **数据库**: MySQL 5.7+
- **Go 版本**: 1.23+
- **API 文档**: Swagger/OpenAPI

## License

MIT
