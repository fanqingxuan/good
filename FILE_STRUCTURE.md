# 项目完整文件清单

## 📁 项目结构

```
good/
│
├── 📂 backend (后端 - GoFrame)
│   │
│   ├── 📂 api/ ............................ API 定义层
│   │   ├── 📂 category/ .................. 分类 API
│   │   │   ├── category.go ............... 接口定义
│   │   │   └── 📂 v1/
│   │   │       └── category.go ........... 请求/响应结构
│   │   ├── 📂 product/ ................... 货品 API
│   │   ├── 📂 unit/ ...................... 单位 API
│   │   ├── 📂 customattr/ ................ 自定义属性 API
│   │   ├── 📂 order/ ..................... 订单 API
│   │   ├── 📂 user/ ...................... 用户 API
│   │   └── 📂 hello/ ..................... 示例 API
│   │
│   ├── 📂 internal/ ....................... 内部代码
│   │   ├── 📂 cmd/
│   │   │   └── cmd.go .................... 入口和路由注册
│   │   ├── 📂 controller/ ................ 控制器实现
│   │   │   ├── 📂 category/
│   │   │   │   ├── category_new.go ...... 工厂函数
│   │   │   │   └── category_v1.go ....... 实现逻辑
│   │   │   ├── 📂 product/
│   │   │   ├── 📂 unit/
│   │   │   ├── 📂 customattr/
│   │   │   ├── 📂 order/
│   │   │   └── 📂 user/
│   │   ├── 📂 util/
│   │   │   └── 📂 pinyin/
│   │   │       └── pinyin.go ............. 拼音转换工具
│   │   └── 📂 packed/
│   │       └── packed.go ................. 资源打包
│   │
│   ├── 📂 manifest/ ....................... 配置和部署
│   │   ├── 📂 config/
│   │   │   └── config.yaml ............... 应用配置
│   │   ├── 📂 docker/
│   │   │   ├── Dockerfile
│   │   │   └── docker.sh
│   │   ├── 📂 deploy/ .................... K8s 部署文件
│   │   └── 📂 sql/
│   │       └── schema.sql ................ 数据库表结构
│   │
│   ├── 📂 hack/
│   │   ├── hack.mk ....................... Make 脚本
│   │   ├── hack-cli.mk ................... CLI 工具脚本
│   │   └── config.yaml ................... 代码生成配置
│   │
│   ├── main.go ............................ 程序入口
│   ├── go.mod ............................. Go 模块定义
│   ├── go.sum ............................. 依赖校验
│   ├── Makefile ........................... 构建脚本
│   └── .gitignore ......................... Git 忽略文件
│
├── 📂 frontend/ (前端 - Vue + Element UI)
│   │
│   ├── 📂 public/
│   │   └── index.html ..................... HTML 模板
│   │
│   ├── 📂 src/
│   │   ├── 📂 api/ ........................ API 接口封装
│   │   │   ├── user.js .................... 用户 API
│   │   │   ├── category.js ................ 分类 API
│   │   │   ├── product.js ................. 货品 API
│   │   │   └── order.js ................... 订单 API
│   │   │
│   │   ├── 📂 components/ ................. 公共组件
│   │   │   └── 📂 Pagination/
│   │   │       └── index.vue .............. 分页组件
│   │   │
│   │   ├── 📂 layout/ ..................... 布局组件
│   │   │   ├── index.vue .................. 主布局
│   │   │   └── 📂 components/
│   │   │       └── AppMain.vue ............ 内容区域
│   │   │
│   │   ├── 📂 router/ ..................... 路由配置
│   │   │   └── index.js ................... 路由定义
│   │   │
│   │   ├── 📂 store/ ...................... Vuex 状态管理
│   │   │   ├── index.js ................... Store 入口
│   │   │   ├── getters.js ................. Getters
│   │   │   └── 📂 modules/
│   │   │       └── user.js ................ 用户模块
│   │   │
│   │   ├── 📂 styles/ ..................... 全局样式
│   │   │   ├── index.scss ................. 主样式文件
│   │   │   └── variables.scss ............. 变量定义
│   │   │
│   │   ├── 📂 utils/ ...................... 工具函数
│   │   │   ├── auth.js .................... 认证工具
│   │   │   └── request.js ................. Axios 封装
│   │   │
│   │   ├── 📂 views/ ...................... 页面组件
│   │   │   ├── 📂 login/
│   │   │   │   └── index.vue .............. 登录页
│   │   │   ├── 📂 dashboard/
│   │   │   │   └── index.vue .............. 首页
│   │   │   ├── 📂 category/
│   │   │   │   └── index.vue .............. 分类管理页
│   │   │   ├── 📂 product/
│   │   │   │   └── index.vue .............. 货品管理页
│   │   │   ├── 📂 order/
│   │   │   │   └── index.vue .............. 订单管理页
│   │   │   └── 📂 user/
│   │   │       └── index.vue .............. 用户管理页
│   │   │
│   │   ├── App.vue ........................ 根组件
│   │   ├── main.js ........................ 入口文件
│   │   └── permission.js .................. 权限控制
│   │
│   ├── .env.development ................... 开发环境变量
│   ├── .env.production .................... 生产环境变量
│   ├── .eslintrc.js ....................... ESLint 配置
│   ├── .eslintignore ...................... ESLint 忽略
│   ├── .gitignore ......................... Git 忽略文件
│   ├── babel.config.js .................... Babel 配置
│   ├── package.json ....................... NPM 配置
│   ├── vue.config.js ...................... Vue CLI 配置
│   └── README.md .......................... 前端文档
│
└── 📂 docs/ (文档目录)
    ├── CLAUDE.md .......................... 开发指南
    ├── README_API.md ...................... API 文档
    ├── API_EXAMPLES.md .................... API 使用示例
    ├── DEPLOYMENT.md ...................... 部署指南
    ├── FULL_DEPLOYMENT_GUIDE.md ........... 完整部署指南
    ├── PROJECT_SUMMARY.md ................. 项目总结
    ├── PROJECT_DELIVERY.md ................ 项目交付文档
    └── QUICK_START.md ..................... 快速启动指南
```

## 📊 统计信息

### 后端代码

| 类型 | 数量 |
|-----|------|
| API 接口定义 | 6 个模块 |
| 控制器 | 6 个 |
| API 端点 | 29 个 |
| 数据库表 | 8 张 |
| 工具类 | 1 个 (拼音) |

### 前端代码

| 类型 | 数量 |
|-----|------|
| 页面组件 | 6 个 |
| API 模块 | 4 个 |
| 路由 | 5 个 |
| Vuex 模块 | 1 个 |
| 公共组件 | 1 个 |

### 文档

| 类型 | 数量 |
|-----|------|
| 技术文档 | 8 个 |
| 配置文件 | 10+ 个 |
| 部署脚本 | 5+ 个 |

## 🎯 核心文件说明

### 必看文件（新人必读）

1. **QUICK_START.md** - 快速启动指南，5分钟上手
2. **CLAUDE.md** - 开发指南，了解项目架构
3. **README_API.md** - API 文档，后端接口说明
4. **frontend/README.md** - 前端文档，前端开发指南

### 配置文件

1. **manifest/config/config.yaml** - 后端配置（数据库连接等）
2. **hack/config.yaml** - 代码生成配置
3. **frontend/vue.config.js** - 前端配置（代理、端口等）
4. **frontend/.env.development** - 开发环境变量

### 数据库相关

1. **manifest/sql/schema.sql** - 完整的数据库表结构
2. 包含 8 张表的定义
3. 包含默认管理员账号（需要手动创建）

### 部署相关

1. **DEPLOYMENT.md** - 基础部署指南
2. **FULL_DEPLOYMENT_GUIDE.md** - 生产环境完整部署
3. **manifest/docker/** - Docker 部署文件
4. **manifest/deploy/** - Kubernetes 部署文件

## 📝 文件用途说明

### 后端关键文件

| 文件 | 用途 | 是否可编辑 |
|-----|------|----------|
| `api/*/category.go` | 接口定义 | ❌ 自动生成 |
| `api/*/v1/*.go` | 请求响应结构 | ✅ 手动编辑 |
| `internal/controller/*_new.go` | 工厂函数 | ❌ 自动生成 |
| `internal/controller/*_v1.go` | 业务逻辑 | ✅ 手动编辑 |
| `internal/cmd/cmd.go` | 路由注册 | ✅ 手动编辑 |
| `manifest/config/config.yaml` | 配置文件 | ✅ 手动编辑 |

### 前端关键文件

| 文件 | 用途 | 是否可编辑 |
|-----|------|----------|
| `src/api/*.js` | API 封装 | ✅ 手动编辑 |
| `src/views/*/*.vue` | 页面组件 | ✅ 手动编辑 |
| `src/router/index.js` | 路由配置 | ✅ 手动编辑 |
| `src/store/modules/*.js` | 状态管理 | ✅ 手动编辑 |
| `vue.config.js` | 构建配置 | ✅ 手动编辑 |

## 🔧 工作流程

### 后端开发流程

1. 在 `api/*/v1/*.go` 定义 API 结构
2. （可选）运行 `make ctrl` 生成接口
3. 在 `internal/controller/*_v1.go` 实现业务逻辑
4. 在 `internal/cmd/cmd.go` 注册路由
5. 运行 `go run main.go` 测试

### 前端开发流程

1. 在 `src/api/*.js` 定义 API 接口
2. 在 `src/views/*/*.vue` 开发页面
3. 在 `src/router/index.js` 配置路由
4. 运行 `npm run dev` 测试
5. 运行 `npm run build` 构建生产版本

## 📦 依赖管理

### 后端依赖

主要依赖：
- `github.com/gogf/gf/v2` - GoFrame 框架
- MySQL 驱动（内置）

### 前端依赖

主要依赖：
- `vue` - Vue 框架
- `element-ui` - UI 组件库
- `axios` - HTTP 客户端
- `vue-router` - 路由
- `vuex` - 状态管理

## 🚀 快速查找

### 我想...

**修改数据库连接**
→ `manifest/config/config.yaml`

**添加新的 API 接口**
→ `api/*/v1/*.go` + `internal/controller/*_v1.go`

**修改前端页面**
→ `frontend/src/views/*/*.vue`

**修改前端 API 请求地址**
→ `frontend/vue.config.js` (开发) 或 `frontend/.env.production` (生产)

**查看 API 文档**
→ 启动后端后访问 http://localhost:8000/swagger

**部署到生产环境**
→ 查看 `FULL_DEPLOYMENT_GUIDE.md`

## 📞 获取帮助

1. **快速问题** → 查看 `QUICK_START.md`
2. **开发问题** → 查看 `CLAUDE.md`
3. **API 问题** → 查看 `README_API.md` 和 `API_EXAMPLES.md`
4. **部署问题** → 查看 `DEPLOYMENT.md`

---

**文档版本**: v1.0.0
**最后更新**: 2025-01-03
**维护状态**: ✅ 活跃维护
