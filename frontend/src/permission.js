import router from './router'
import store from './store'
import { Message } from 'element-ui'
import NProgress from 'nprogress'
import 'nprogress/nprogress.css'
import { getToken } from '@/utils/auth'

NProgress.configure({ showSpinner: false })

const whiteList = ['/login', '/register']

router.beforeEach(async(to, from, next) => {
  NProgress.start()

  const hasToken = getToken()

  if (hasToken) {
    if (to.path === '/login' || to.path === '/register') {
      next({ path: '/' })
      NProgress.done()
    } else {
      // 获取用户信息
      const userInfo = store.state.user.userInfo

      // 检查用户信息是否完整（必须包含userType）
      if (!userInfo || userInfo.userType === undefined || userInfo.userType === null) {
        // 用户信息不完整，清除登录状态并重定向到登录页
        await store.dispatch('user/logout')
        Message.warning('登录信息已过期，请重新登录')
        next(`/login?redirect=${to.path}`)
        NProgress.done()
        return
      }

      const userType = userInfo.userType

      // 检查路由权限
      if (to.meta && to.meta.roles) {
        // 如果路由定义了roles，检查用户类型是否在允许列表中
        if (to.meta.roles.includes(userType)) {
          next()
        } else {
          // 用户无权限访问该路由，重定向到有权限的页面
          Message.error('无权限访问该页面')
          // 根据用户类型重定向到默认页面
          if (userType === 1) {
            // 超级管理员默认到首页
            next({ path: '/dashboard' })
          } else if (userType === 2) {
            // 普通管理员默认到首页
            next({ path: '/dashboard' })
          } else if (userType === 3) {
            // 普通用户默认到报价单管理
            next({ path: '/order/index' })
          } else if (userType === 4) {
            // 供应商默认到首页
            next({ path: '/dashboard' })
          } else {
            // 未知用户类型，重定向到登录页
            next({ path: '/login' })
          }
          NProgress.done()
        }
      } else {
        // 没有定义roles的路由，允许所有已登录用户访问
        next()
      }
    }
  } else {
    if (whiteList.indexOf(to.path) !== -1) {
      next()
    } else {
      next(`/login?redirect=${to.path}`)
      NProgress.done()
    }
  }
})

router.afterEach(() => {
  NProgress.done()
})
