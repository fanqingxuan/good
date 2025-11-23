<template>
  <div class="dashboard-container">
    <div class="welcome-section">
      <div class="welcome-content">
        <h1 class="welcome-title">欢迎使用产品管理系统</h1>
        <p class="welcome-subtitle">全面管理您的产品、报价单和业务数据</p>
      </div>
      <div class="welcome-decoration">
        <i class="el-icon-s-data"></i>
      </div>
    </div>

    <el-row :gutter="20" class="stats-row">
      <el-col :xs="12" :sm="12" :md="8" v-if="hasProductAccess">
        <div class="stat-card stat-card-success" v-loading="loading">
          <div class="stat-icon">
            <i class="el-icon-goods"></i>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.productCount }}</div>
            <div class="stat-label">产品总数</div>
          </div>
        </div>
      </el-col>

      <el-col :xs="12" :sm="12" :md="8">
        <div class="stat-card stat-card-warning" v-loading="loading">
          <div class="stat-icon">
            <i class="el-icon-document"></i>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.orderCount }}</div>
            <div class="stat-label">报价单总数</div>
          </div>
        </div>
      </el-col>

      <el-col :xs="12" :sm="12" :md="8" v-if="hasUserAccess">
        <div class="stat-card stat-card-info" v-loading="loading">
          <div class="stat-icon">
            <i class="el-icon-user"></i>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.userCount }}</div>
            <div class="stat-label">用户总数</div>
          </div>
        </div>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :xs="24" :sm="12" :md="6" v-for="module in visibleModules" :key="module.path">
        <el-card shadow="hover" class="module-card" @click.native="navigateTo(module.path)">
          <div class="module-content">
            <div class="module-icon" :style="{ background: module.color }">
              <i :class="module.icon"></i>
            </div>
            <div class="module-info">
              <h3>{{ module.title }}</h3>
              <p>{{ module.description }}</p>
            </div>
            <div class="module-arrow">
              <i class="el-icon-arrow-right"></i>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import { getProductList } from '@/api/product'
import { getOrderList } from '@/api/order'
import { getUserList } from '@/api/user'

export default {
  name: 'Dashboard',
  data() {
    return {
      stats: {
        productCount: 0,
        orderCount: 0,
        userCount: 0
      },
      loading: false,
      modules: [
        {
          title: '自定义属性',
          description: '配置产品属性',
          icon: 'el-icon-setting',
          color: 'linear-gradient(135deg, #722ed1 0%, #531dab 100%)',
          path: '/custom-attr/index',
          roles: [1] // 只有超级管理员
        },
        {
          title: '产品管理',
          description: '管理产品信息',
          icon: 'el-icon-goods',
          color: 'linear-gradient(135deg, #52c41a 0%, #389e0d 100%)',
          path: '/product/index',
          roles: [1, 2, 4] // 超级管理员、普通管理员和供应商
        },
        {
          title: '报价单管理',
          description: '管理报价单信息',
          icon: 'el-icon-document',
          color: 'linear-gradient(135deg, #faad14 0%, #d48806 100%)',
          path: '/order/index',
          roles: [1, 2, 3, 4] // 所有用户
        },
        {
          title: '用户管理',
          description: '管理系统用户',
          icon: 'el-icon-user',
          color: 'linear-gradient(135deg, #f5222d 0%, #cf1322 100%)',
          path: '/user/index',
          roles: [1] // 只有超级管理员
        }
      ]
    }
  },
  computed: {
    userType() {
      const userInfo = this.$store.state.user.userInfo
      return userInfo ? userInfo.userType : 0
    },
    hasProductAccess() {
      // userType 1=超级管理员, 2=普通管理员, 4=供应商 可以访问产品
      return this.userType === 1 || this.userType === 2 || this.userType === 4
    },
    hasUserAccess() {
      // 只有超级管理员可以访问用户管理
      return this.userType === 1
    },
    visibleModules() {
      // 根据用户类型过滤模块
      return this.modules.filter(module => {
        return module.roles.includes(this.userType)
      })
    }
  },
  created() {
    this.loadStats()
  },
  methods: {
    async loadStats() {
      this.loading = true
      try {
        // 根据权限请求统计数据
        const promises = []

        // 产品统计 - 超级管理员和普通管理员可见
        if (this.hasProductAccess) {
          promises.push(getProductList({ page: 1, size: 1 }).catch(() => ({ total: 0 })))
        } else {
          promises.push(Promise.resolve({ total: 0 }))
        }

        // 报价单统计 - 所有用户可见
        promises.push(getOrderList({ page: 1, size: 1 }).catch(() => ({ total: 0 })))

        // 用户统计 - 只有超级管理员可见
        if (this.hasUserAccess) {
          promises.push(getUserList({ page: 1, size: 1 }).catch(() => ({ total: 0 })))
        } else {
          promises.push(Promise.resolve({ total: 0 }))
        }

        const [productRes, orderRes, userRes] = await Promise.all(promises)

        this.stats = {
          productCount: productRes.total || 0,
          orderCount: orderRes.total || 0,
          userCount: userRes.total || 0
        }
      } catch (error) {
        console.error('Failed to load stats:', error)
        this.$message.error('加载统计数据失败')
      } finally {
        this.loading = false
      }
    },
    navigateTo(path) {
      this.$router.push(path)
    }
  }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';
@import '@/styles/mixins.scss';

.dashboard-container {
  padding: 0;
}

.welcome-section {
  background: linear-gradient(135deg, #1890ff 0%, #0050b3 100%);
  border-radius: $border-radius-large;
  padding: 40px;
  margin-bottom: 24px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  position: relative;
  overflow: hidden;
  box-shadow: $box-shadow-base;

  &::before {
    content: '';
    position: absolute;
    top: -50%;
    right: -10%;
    width: 400px;
    height: 400px;
    background: rgba(255, 255, 255, 0.1);
    border-radius: 50%;
  }

  .welcome-content {
    position: relative;
    z-index: 1;

    .welcome-title {
      font-size: 32px;
      font-weight: 700;
      color: white;
      margin: 0 0 12px 0;
    }

    .welcome-subtitle {
      font-size: 16px;
      color: rgba(255, 255, 255, 0.9);
      margin: 0;
    }
  }

  .welcome-decoration {
    position: relative;
    z-index: 1;

    i {
      font-size: 100px;
      color: rgba(255, 255, 255, 0.2);
    }
  }
}

.stats-row {
  margin-bottom: 24px;

  .stat-card {
    background: white;
    border-radius: $border-radius-large;
    padding: 24px;
    display: flex;
    align-items: center;
    gap: 20px;
    box-shadow: $box-shadow-light;
    transition: all 0.3s;
    margin-bottom: 20px;
    cursor: pointer;

    &:hover {
      transform: translateY(-4px);
      box-shadow: $box-shadow-base;
    }

    .stat-icon {
      width: 60px;
      height: 60px;
      border-radius: 12px;
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 28px;
      color: white;
      flex-shrink: 0;
    }

    .stat-content {
      flex: 1;

      .stat-value {
        font-size: 28px;
        font-weight: 700;
        color: $text-primary;
        margin-bottom: 4px;
      }

      .stat-label {
        font-size: 14px;
        color: $text-secondary;
      }
    }

    &.stat-card-primary .stat-icon {
      background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
    }

    &.stat-card-success .stat-icon {
      background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
    }

    &.stat-card-warning .stat-icon {
      background: linear-gradient(135deg, #faad14 0%, #d48806 100%);
    }

    &.stat-card-info .stat-icon {
      background: linear-gradient(135deg, #13c2c2 0%, #08979c 100%);
    }
  }
}

.module-card {
  margin-bottom: 20px;
  cursor: pointer;
  transition: all 0.3s;
  border-radius: $border-radius-large;

  &:hover {
    transform: translateY(-4px);
    box-shadow: $box-shadow-base;

    .module-arrow {
      transform: translateX(4px);
    }
  }

  ::v-deep .el-card__body {
    padding: 0;
  }

  .module-content {
    padding: 24px;
    display: flex;
    align-items: center;
    gap: 16px;
    position: relative;

    .module-icon {
      width: 56px;
      height: 56px;
      border-radius: 12px;
      display: flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;

      i {
        font-size: 28px;
        color: white;
      }
    }

    .module-info {
      flex: 1;

      h3 {
        font-size: 16px;
        font-weight: 600;
        color: $text-primary;
        margin: 0 0 6px 0;
      }

      p {
        font-size: 13px;
        color: $text-secondary;
        margin: 0;
      }
    }

    .module-arrow {
      font-size: 18px;
      color: $text-placeholder;
      transition: transform 0.3s;
    }
  }
}

// 响应式设计
@media screen and (max-width: 768px) {
  .welcome-section {
    padding: 24px;

    .welcome-content {
      .welcome-title {
        font-size: 24px;
      }

      .welcome-subtitle {
        font-size: 14px;
      }
    }

    .welcome-decoration {
      display: none;
    }
  }

  .stat-card {
    .stat-icon {
      width: 50px;
      height: 50px;
      font-size: 24px;
    }

    .stat-content {
      .stat-value {
        font-size: 24px;
      }
    }
  }
}
</style>
