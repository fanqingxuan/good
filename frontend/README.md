# 产品管理系统 - 前端

基于 Vue 2 + Element UI 开发的产品管理系统前端界面。

## 功能特性

- 🔐 **用户登录** - 支持用户认证和权限管理
- 📁 **分类管理** - 产品分类的增删改查
- 📦 **产品管理** - 产品信息管理，支持拼音搜索
- 📋 **订单管理** - 订单创建、编辑、查看、废弃
- 👥 **用户管理** - 系统用户管理

## 技术栈

- **Vue 2.6** - 渐进式 JavaScript 框架
- **Element UI 2.15** - 基于 Vue 2.0 的桌面端组件库
- **Vue Router** - 路由管理
- **Vuex** - 状态管理
- **Axios** - HTTP 请求库
- **SCSS** - CSS 预处理器

## 项目结构

```
frontend/
├── public/                # 静态资源
│   └── index.html
├── src/
│   ├── api/              # API 接口
│   │   ├── user.js
│   │   ├── category.js
│   │   ├── product.js
│   │   └── order.js
│   ├── components/       # 公共组件
│   │   └── Pagination/
│   ├── layout/          # 布局组件
│   │   ├── index.vue
│   │   └── components/
│   ├── router/          # 路由配置
│   │   └── index.js
│   ├── store/           # Vuex 状态管理
│   │   ├── index.js
│   │   ├── getters.js
│   │   └── modules/
│   ├── styles/          # 全局样式
│   │   ├── index.scss
│   │   └── variables.scss
│   ├── utils/           # 工具函数
│   │   ├── auth.js
│   │   └── request.js
│   ├── views/           # 页面组件
│   │   ├── login/
│   │   ├── dashboard/
│   │   ├── category/
│   │   ├── product/
│   │   ├── order/
│   │   └── user/
│   ├── App.vue          # 根组件
│   ├── main.js          # 入口文件
│   └── permission.js    # 权限控制
├── package.json
└── vue.config.js        # Vue CLI 配置
```

## 快速开始

### 环境要求

- Node.js 14+
- npm 6+ 或 yarn

### 安装依赖

```bash
cd frontend
npm install
```

### 开发环境运行

```bash
npm run dev
```

访问 http://localhost:9527

### 生产环境构建

```bash
npm run build
```

构建产物在 `dist/` 目录

## 配置说明

### API 代理配置

编辑 `vue.config.js`:

```javascript
devServer: {
  port: 9527,
  proxy: {
    '/api': {
      target: 'http://localhost:8000',  // 后端 API 地址
      changeOrigin: true
    }
  }
}
```

### 环境变量

创建 `.env.development`:

```
VUE_APP_BASE_API = /api/v1
```

创建 `.env.production`:

```
VUE_APP_BASE_API = https://your-api-domain.com/api/v1
```

## 主要页面

### 登录页面

- 路径: `/login`
- 功能: 用户登录认证
- 默认账号: admin / admin123

### 首页

- 路径: `/dashboard`
- 功能: 系统首页，显示功能模块入口

### 分类管理

- 路径: `/category/index`
- 功能:
  - 分类列表展示
  - 新增/编辑/删除分类
  - 分页查询

### 产品管理

- 路径: `/product/index`
- 功能:
  - 产品列表展示
  - 支持模糊搜索（名称/首字母/编号）
  - 按分类筛选
  - 新增/编辑/删除产品
  - 分页查询

### 订单管理

- 路径: `/order/index`
- 功能:
  - 订单列表展示
  - 多条件搜索（单号/产品/时间）
  - 订单详情查看
  - 新增/编辑订单
  - 废弃订单
  - 分页查询

### 用户管理

- 路径: `/user/index`
- 功能:
  - 用户列表展示
  - 搜索用户
  - 新增/编辑用户
  - 修改密码
  - 启用/禁用用户
  - 分页查询

## API 接口对接

所有 API 请求通过 `src/utils/request.js` 封装的 axios 实例发送。

### 请求拦截器

自动添加认证 token:

```javascript
config.headers['Authorization'] = 'Bearer ' + token
```

### 响应拦截器

统一处理响应数据和错误:

```javascript
if (res.code !== 0) {
  Message.error(res.message)
  return Promise.reject(new Error(res.message))
}
return res.data
```

## 权限控制

使用路由守卫 (`src/permission.js`) 实现权限控制:

- 未登录用户跳转到登录页
- 已登录用户访问登录页跳转到首页
- 白名单页面无需认证

## 开发规范

### 命名规范

- 文件名: kebab-case (如: `user-list.vue`)
- 组件名: PascalCase (如: `UserList`)
- 变量/方法: camelCase (如: `getUserList`)

### 代码风格

- 使用 ESLint 进行代码检查
- 使用 2 空格缩进
- 使用单引号

### Git 提交规范

```
feat: 新功能
fix: 修复 bug
docs: 文档更新
style: 代码格式调整
refactor: 重构
test: 测试相关
chore: 构建/工具链相关
```

## 常见问题

### 1. 跨域问题

确保 `vue.config.js` 中的代理配置正确，且后端开启了 CORS。

### 2. 登录后跳转 404

检查路由配置是否正确，确保路由 mode 设置正确。

### 3. Element UI 样式未生效

确保在 `main.js` 中正确引入了 Element UI 的样式文件:

```javascript
import 'element-ui/lib/theme-chalk/index.css'
```

### 4. 开发环境 API 请求失败

1. 检查后端服务是否启动 (http://localhost:8000)
2. 检查 `vue.config.js` 中的 proxy 配置
3. 查看浏览器控制台的网络请求

## 浏览器支持

- Chrome (推荐)
- Firefox
- Safari
- Edge

不支持 IE 浏览器。

## 部署

### Nginx 配置示例

```nginx
server {
    listen 80;
    server_name your-domain.com;
    root /var/www/html/frontend/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://localhost:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### Docker 部署

创建 `Dockerfile`:

```dockerfile
FROM node:14-alpine as build-stage
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

FROM nginx:alpine as production-stage
COPY --from=build-stage /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

构建和运行:

```bash
docker build -t product-frontend .
docker run -p 80:80 product-frontend
```

## License

MIT
