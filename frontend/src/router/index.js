import Vue from 'vue'
import Router from 'vue-router'

Vue.use(Router)

import Layout from '@/layout'

export const constantRoutes = [
  {
    path: '/login',
    component: () => import('@/views/login/index'),
    hidden: true
  },
  {
    path: '/register',
    component: () => import('@/views/register/index'),
    hidden: true
  },
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index'),
        meta: { title: '首页', icon: 'el-icon-s-home', roles: [1, 2, 4] } // 超级管理员、普通管理员和供应商可见
      }
    ]
  },
  {
    path: '/product',
    component: Layout,
    children: [
      {
        path: 'index',
        name: 'Product',
        component: () => import('@/views/product/index'),
        meta: { title: '产品管理', icon: 'el-icon-goods', roles: [1, 2, 4] } // 超级管理员、普通管理员和供应商可见
      }
    ]
  },
  {
    path: '/custom-attr',
    component: Layout,
    children: [
      {
        path: 'index',
        name: 'CustomAttr',
        component: () => import('@/views/custom-attr/index'),
        meta: { title: '自定义属性', icon: 'el-icon-setting', roles: [1] } // 只有超级管理员可见
      }
    ]
  },
  {
    path: '/order',
    component: Layout,
    children: [
      {
        path: 'index',
        name: 'Order',
        component: () => import('@/views/order/index'),
        meta: { title: '报价单管理', icon: 'el-icon-document', roles: [1, 2, 3, 4] } // 所有用户可见
      }
    ]
  },
  {
    path: '/user',
    component: Layout,
    children: [
      {
        path: 'index',
        name: 'User',
        component: () => import('@/views/user/index'),
        meta: { title: '用户管理', icon: 'el-icon-user', roles: [1] } // 只有超级管理员可见
      }
    ]
  },
  {
    path: '/calculator',
    component: Layout,
    children: [
      {
        path: 'device-mapping',
        name: 'DeviceMapping',
        component: () => import('@/views/calculator/device-mapping'),
        meta: { title: '设备产品映射', icon: 'el-icon-connection', roles: [1] } // 只有超级管理员可见
      }
    ]
  }
]

const createRouter = () => new Router({
  mode: 'history',
  scrollBehavior: () => ({ y: 0 }),
  routes: constantRoutes
})

const router = createRouter()

export function resetRouter() {
  const newRouter = createRouter()
  router.matcher = newRouter.matcher
}

export default router
