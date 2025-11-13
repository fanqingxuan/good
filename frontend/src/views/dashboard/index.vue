<template>
  <div class="dashboard-container">
    <div class="dashboard-text">
      <h2>欢迎使用货品管理系统</h2>
      <p>请从左侧菜单选择功能模块</p>

      <el-row :gutter="20" style="margin-top: 40px;">
        <el-col :span="6">
          <el-card shadow="hover">
            <div class="card-content">
              <i class="el-icon-folder card-icon"></i>
              <div class="card-text">
                <h3>分类管理</h3>
                <p>管理货品分类</p>
              </div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover">
            <div class="card-content">
              <i class="el-icon-goods card-icon"></i>
              <div class="card-text">
                <h3>货品管理</h3>
                <p>管理货品信息</p>
              </div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover">
            <div class="card-content">
              <i class="el-icon-document card-icon"></i>
              <div class="card-text">
                <h3>订单管理</h3>
                <p>管理订单信息</p>
              </div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover">
            <div class="card-content">
              <i class="el-icon-user card-icon"></i>
              <div class="card-text">
                <h3>用户管理</h3>
                <p>管理系统用户</p>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script>
export default {
  name: 'Dashboard'
}
</script>

<style lang="scss" scoped>
.dashboard-container {
  padding: 32px;
  background-color: #fff;
  border-radius: 4px;

  .dashboard-text {
    h2 {
      font-size: 28px;
      margin-bottom: 10px;
      color: #303133;
    }

    p {
      font-size: 16px;
      color: #909399;
    }
  }

  .card-content {
    display: flex;
    align-items: center;

    .card-icon {
      font-size: 48px;
      color: #409EFF;
      margin-right: 20px;
    }

    .card-text {
      h3 {
        font-size: 18px;
        margin-bottom: 5px;
        color: #303133;
      }

      p {
        font-size: 14px;
        color: #909399;
      }
    }
  }
}
</style>
