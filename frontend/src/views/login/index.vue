<template>
  <div class="login-container">
    <div class="login-background">
      <div class="bg-circles">
        <div class="circle circle-1"></div>
        <div class="circle circle-2"></div>
        <div class="circle circle-3"></div>
      </div>
    </div>

    <div class="login-content">
      <div class="login-card">
        <div class="brand-section">
          <div class="brand-logo">
            <i class="el-icon-s-goods"></i>
          </div>
          <h2 class="brand-title">产品管理系统</h2>
          <p class="brand-subtitle">Product Management System</p>
        </div>

        <el-form
          ref="loginForm"
          :model="loginForm"
          :rules="loginRules"
          class="login-form"
          auto-complete="on"
        >
          <el-form-item prop="username">
            <el-input
              ref="username"
              v-model="loginForm.username"
              placeholder="请输入用户名"
              name="username"
              type="text"
              tabindex="1"
              auto-complete="on"
              prefix-icon="el-icon-user"
              size="large"
            />
          </el-form-item>

          <el-form-item prop="password">
            <el-input
              :key="passwordType"
              ref="password"
              v-model="loginForm.password"
              :type="passwordType"
              placeholder="请输入密码"
              name="password"
              tabindex="2"
              auto-complete="on"
              prefix-icon="el-icon-lock"
              size="large"
              @keyup.enter.native="handleLogin"
            >
              <i
                slot="suffix"
                :class="passwordType === 'password' ? 'el-icon-view' : 'el-icon-delete'"
                class="password-toggle"
                @click="showPwd"
              />
            </el-input>
          </el-form-item>

          <el-button
            :loading="loading"
            type="primary"
            size="large"
            class="login-button"
            @click.native.prevent="handleLogin"
          >
            <span v-if="!loading">立即登录</span>
            <span v-else>登录中...</span>
          </el-button>

          <div class="register-link">
            <span>还没有账号？</span>
            <el-button type="text" @click="goToRegister">立即注册</el-button>
          </div>
        </el-form>

        <div class="login-footer">
          <p>© 2025 产品管理系统 All Rights Reserved</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { login } from '@/api/user'
import { setToken } from '@/utils/auth'

export default {
  name: 'Login',
  data() {
    return {
      loginForm: {
        username: '',
        password: ''
      },
      loginRules: {
        username: [{ required: true, trigger: 'blur', message: '请输入用户名' }],
        password: [{ required: true, trigger: 'blur', message: '请输入密码' }]
      },
      loading: false,
      passwordType: 'password',
      redirect: undefined
    }
  },
  watch: {
    $route: {
      handler: function(route) {
        this.redirect = route.query && route.query.redirect
      },
      immediate: true
    }
  },
  methods: {
    showPwd() {
      if (this.passwordType === 'password') {
        this.passwordType = ''
      } else {
        this.passwordType = 'password'
      }
      this.$nextTick(() => {
        this.$refs.password.focus()
      })
    },
    handleLogin() {
      this.$refs.loginForm.validate(valid => {
        if (valid) {
          this.loading = true
          login(this.loginForm)
            .then(response => {
              setToken(response.token)
              this.$store.commit('user/SET_USER_INFO', response.userInfo)
              this.$router.push({ path: this.redirect || '/' })
              this.loading = false
            })
            .catch(error => {
              this.loading = false
              this.$message({
                message: error.message || '登录失败',
                type: 'error'
              })
            })
        } else {
          return false
        }
      })
    },
    goToRegister() {
      this.$router.push({ path: '/register' })
    }
  }
}
</script>

<style lang="scss" scoped>
.login-container {
  min-height: 100vh;
  width: 100%;
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
}

.login-background {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, #0f2027 0%, #203a43 50%, #2c5364 100%);
  z-index: 0;

  .bg-circles {
    position: absolute;
    width: 100%;
    height: 100%;
    overflow: hidden;

    .circle {
      position: absolute;
      border-radius: 50%;
      background: rgba(255, 255, 255, 0.1);
      animation: float 20s infinite ease-in-out;

      &.circle-1 {
        width: 300px;
        height: 300px;
        top: -100px;
        left: -100px;
        animation-delay: 0s;
      }

      &.circle-2 {
        width: 500px;
        height: 500px;
        bottom: -150px;
        right: -150px;
        animation-delay: 5s;
      }

      &.circle-3 {
        width: 200px;
        height: 200px;
        top: 50%;
        right: 10%;
        animation-delay: 10s;
      }
    }
  }
}

@keyframes float {
  0%, 100% {
    transform: translate(0, 0) scale(1);
  }
  50% {
    transform: translate(50px, 50px) scale(1.1);
  }
}

.login-content {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 450px;
  padding: 20px;
}

.login-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 20px;
  padding: 50px 40px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
  animation: slideUp 0.6s ease-out;
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.brand-section {
  text-align: center;
  margin-bottom: 40px;

  .brand-logo {
    width: 80px;
    height: 80px;
    margin: 0 auto 20px;
    background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
    border-radius: 20px;
    display: flex;
    align-items: center;
    justify-content: center;
    box-shadow: 0 10px 30px rgba(24, 144, 255, 0.4);

    i {
      font-size: 40px;
      color: #fff;
    }
  }

  .brand-title {
    font-size: 32px;
    font-weight: 700;
    color: #2c3e50;
    margin: 0 0 10px 0;
    background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .brand-subtitle {
    font-size: 14px;
    color: #7f8c8d;
    margin: 0;
    letter-spacing: 1px;
  }
}

.login-form {
  .el-form-item {
    margin-bottom: 28px;

    ::v-deep .el-input__inner {
      height: 50px;
      line-height: 50px;
      border-radius: 12px;
      border: 2px solid #e8ecf1;
      padding-left: 45px;
      font-size: 15px;
      transition: all 0.3s;

      &:focus {
        border-color: #1890ff;
        box-shadow: 0 0 0 3px rgba(24, 144, 255, 0.1);
      }
    }

    ::v-deep .el-input__prefix {
      left: 15px;
      font-size: 18px;
      color: #95a5a6;
    }

    ::v-deep .el-input__suffix {
      display: flex;
      align-items: center;
      height: 100%;
      right: 15px;
    }

    .password-toggle {
      cursor: pointer;
      color: #95a5a6;
      font-size: 18px;
      transition: color 0.3s;
      line-height: 1;

      &:hover {
        color: #1890ff;
      }
    }
  }

  .login-button {
    width: 100%;
    height: 50px;
    border-radius: 12px;
    font-size: 16px;
    font-weight: 600;
    background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
    border: none;
    box-shadow: 0 10px 30px rgba(24, 144, 255, 0.3);
    transition: opacity 0.3s;
    margin-top: 10px;

    &:hover,
    &:focus {
      background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
      opacity: 0.9;
    }

    &:active {
      opacity: 1;
    }
  }

  .register-link {
    margin-top: 20px;
    text-align: center;
    font-size: 14px;
    color: #2c3e50;

    span {
      margin-right: 5px;
    }

    .el-button--text {
      color: #1890ff;
      font-weight: 600;
      padding: 0;

      &:hover {
        color: #096dd9;
      }
    }
  }
}

.login-footer {
  margin-top: 30px;
  text-align: center;

  p {
    font-size: 12px;
    color: #95a5a6;
    margin: 0;
  }
}

// 响应式设计
@media screen and (max-width: 768px) {
  .login-card {
    padding: 40px 30px;
  }

  .brand-section {
    .brand-logo {
      width: 60px;
      height: 60px;

      i {
        font-size: 30px;
      }
    }

    .brand-title {
      font-size: 26px;
    }
  }
}
</style>
