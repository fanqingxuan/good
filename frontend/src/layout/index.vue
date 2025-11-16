<template>
  <div class="app-wrapper">
    <div class="sidebar-container">
      <el-menu
        :default-active="activeMenu"
        :background-color="'#001529'"
        :text-color="'#bfcbd9'"
        :active-text-color="'#1890ff'"
        mode="vertical"
        router
        class="sidebar-menu"
      >
        <div class="logo-container">
          <div class="logo-icon">
            <i class="el-icon-s-goods"></i>
          </div>
          <h1 class="sidebar-title">产品管理系统</h1>
        </div>

        <el-menu-item index="/dashboard" class="menu-item-custom">
          <div class="menu-item-content">
            <i class="el-icon-s-home menu-icon"></i>
            <span slot="title" class="menu-text">首页</span>
          </div>
        </el-menu-item>

        <el-menu-item index="/category/index" class="menu-item-custom">
          <div class="menu-item-content">
            <i class="el-icon-folder menu-icon"></i>
            <span slot="title" class="menu-text">分类管理</span>
          </div>
        </el-menu-item>

        <el-menu-item index="/custom-attr/index" class="menu-item-custom">
          <div class="menu-item-content">
            <i class="el-icon-setting menu-icon"></i>
            <span slot="title" class="menu-text">自定义属性</span>
          </div>
        </el-menu-item>

        <el-menu-item index="/product/index" class="menu-item-custom">
          <div class="menu-item-content">
            <i class="el-icon-goods menu-icon"></i>
            <span slot="title" class="menu-text">产品管理</span>
          </div>
        </el-menu-item>

        <el-menu-item index="/order/index" class="menu-item-custom">
          <div class="menu-item-content">
            <i class="el-icon-document menu-icon"></i>
            <span slot="title" class="menu-text">报价单管理</span>
          </div>
        </el-menu-item>

        <el-menu-item index="/user/index" class="menu-item-custom">
          <div class="menu-item-content">
            <i class="el-icon-user menu-icon"></i>
            <span slot="title" class="menu-text">用户管理</span>
          </div>
        </el-menu-item>
      </el-menu>
    </div>

    <div class="main-container">
      <div class="navbar">
        <div class="navbar-left">
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-if="currentRouteName">{{ currentRouteName }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>

        <div class="navbar-right">
          <el-dropdown class="avatar-container" trigger="click">
            <div class="avatar-wrapper">
              <div class="user-avatar">
                <i class="el-icon-user-solid"></i>
              </div>
              <span class="user-name">{{ userName }}</span>
              <i class="el-icon-arrow-down arrow-icon" />
            </div>
            <el-dropdown-menu slot="dropdown" class="user-dropdown">
              <el-dropdown-item @click.native="logout">
                <i class="el-icon-switch-button"></i>
                <span>退出登录</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </el-dropdown>
        </div>
      </div>
      <app-main />
    </div>
  </div>
</template>

<script>
import AppMain from './components/AppMain'

const routeNameMap = {
  '/dashboard': '首页',
  '/category/index': '分类管理',
  '/custom-attr/index': '自定义属性',
  '/product/index': '产品管理',
  '/order/index': '报价单管理',
  '/user/index': '用户管理'
}

export default {
  name: 'Layout',
  components: {
    AppMain
  },
  computed: {
    activeMenu() {
      const route = this.$route
      const { path } = route
      return path
    },
    userName() {
      const userInfo = this.$store.state.user.userInfo
      return userInfo ? userInfo.realName || userInfo.username : '用户'
    },
    currentRouteName() {
      return routeNameMap[this.$route.path] || ''
    }
  },
  methods: {
    async logout() {
      await this.$store.dispatch('user/logout')
      this.$router.push(`/login?redirect=${this.$route.fullPath}`)
    }
  }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';

.app-wrapper {
  position: relative;
  height: 100%;
  width: 100%;
}

.sidebar-container {
  width: $sideBarWidth;
  background-color: $menuBg;
  height: 100%;
  position: fixed;
  top: 0;
  bottom: 0;
  left: 0;
  z-index: 1001;
  overflow: hidden;
  box-shadow: 2px 0 8px rgba(0, 0, 0, 0.15);

  .logo-container {
    width: 100%;
    height: 70px;
    background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    flex-direction: column;
    padding: 10px;
    position: relative;

    .logo-icon {
      width: 40px;
      height: 40px;
      background: rgba(255, 255, 255, 0.2);
      border-radius: 10px;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-bottom: 5px;

      i {
        font-size: 24px;
        color: #fff;
      }
    }

    .sidebar-title {
      margin: 0;
      color: #fff;
      font-weight: 600;
      font-size: 14px;
      text-align: center;
      letter-spacing: 1px;
    }
  }

  .sidebar-menu {
    border: none;
    height: calc(100% - 70px);
    overflow-y: auto;

    &::-webkit-scrollbar {
      width: 6px;
    }

    &::-webkit-scrollbar-thumb {
      background: rgba(255, 255, 255, 0.2);
      border-radius: 3px;
    }
  }

  ::v-deep .menu-item-custom {
    margin: 4px 8px;
    border-radius: 8px;
    overflow: hidden;
    transition: all 0.3s;

    &:hover {
      background-color: $menuHover !important;
    }

    &.is-active {
      background: linear-gradient(90deg, rgba(24, 144, 255, 0.15) 0%, rgba(9, 109, 217, 0.05) 100%) !important;
      position: relative;

      &::before {
        content: '';
        position: absolute;
        left: 0;
        top: 0;
        bottom: 0;
        width: 3px;
        background: linear-gradient(180deg, #1890ff 0%, #096dd9 100%);
      }

      .menu-item-content {
        .menu-icon {
          color: #1890ff;
          transform: scale(1.1);
        }

        .menu-text {
          color: #1890ff;
          font-weight: 600;
        }
      }
    }

    .menu-item-content {
      display: flex;
      align-items: center;
      padding: 2px 0;

      .menu-icon {
        font-size: 18px;
        margin-right: 12px;
        transition: all 0.3s;
        min-width: 18px;
      }

      .menu-text {
        font-size: 14px;
        transition: all 0.3s;
      }
    }
  }
}

.main-container {
  min-height: 100%;
  transition: margin-left 0.28s;
  margin-left: $sideBarWidth;
  position: relative;
  background-color: $bg-color;
}

.navbar {
  height: 60px;
  background: $navbar-bg;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  position: sticky;
  top: 0;
  z-index: 999;

  .navbar-left {
    flex: 1;

    ::v-deep .el-breadcrumb {
      font-size: 14px;
      line-height: 60px;

      .el-breadcrumb__inner {
        color: $text-regular;
        font-weight: 500;

        &.is-link {
          color: $text-secondary;

          &:hover {
            color: $primary-color;
          }
        }
      }
    }
  }

  .navbar-right {
    display: flex;
    align-items: center;

    .avatar-container {
      cursor: pointer;
      transition: all 0.3s;

      &:hover {
        .avatar-wrapper {
          .user-avatar {
            background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
          }
        }
      }

      .avatar-wrapper {
        display: flex;
        align-items: center;
        gap: 10px;

        .user-avatar {
          width: 36px;
          height: 36px;
          border-radius: 50%;
          background: linear-gradient(135deg, #40a9ff 0%, #1890ff 100%);
          display: flex;
          align-items: center;
          justify-content: center;
          transition: all 0.3s;

          i {
            font-size: 18px;
            color: #fff;
          }
        }

        .user-name {
          font-size: 14px;
          color: $text-primary;
          font-weight: 500;
        }

        .arrow-icon {
          font-size: 12px;
          color: $text-secondary;
          transition: transform 0.3s;
        }
      }
    }
  }
}

::v-deep .user-dropdown {
  margin-top: 10px !important;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);

  .el-dropdown-menu__item {
    padding: 12px 20px;
    display: flex;
    align-items: center;
    gap: 8px;

    i {
      font-size: 16px;
    }

    &:hover {
      background-color: #f5f7fa;
      color: $primary-color;
    }
  }
}
</style>
