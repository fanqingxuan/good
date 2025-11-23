<template>
  <div class="app-container">
    <div class="filter-container">
      <el-input
        v-model="listQuery.keyword"
        placeholder="搜索用户名/姓名/手机号"
        style="width: 300px;"
        class="filter-item"
        @keyup.enter.native="handleFilter"
      />
      <el-button
        class="filter-item"
        type="primary"
        icon="el-icon-search"
        @click="handleFilter"
      >
        搜索
      </el-button>
      <el-button
        class="filter-item"
        style="margin-left: 10px;"
        type="primary"
        icon="el-icon-plus"
        @click="handleCreate"
      >
        新增用户
      </el-button>
    </div>

    <el-table
      v-loading="listLoading"
      :data="list"
      border
      fit
      highlight-current-row
      style="width: 100%;"
    >
      <el-table-column label="ID" prop="id" align="center" width="80" />
      <el-table-column label="用户名" min-width="120px">
        <template slot-scope="{row}">
          <span>{{ row.username }}</span>
        </template>
      </el-table-column>
      <el-table-column label="真实姓名" min-width="120px">
        <template slot-scope="{row}">
          <span>{{ row.realName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="用户类型" width="120px" align="center">
        <template slot-scope="{row}">
          <span v-if="row.userType === 1">超级管理员</span>
          <span v-else-if="row.userType === 2">普通管理员</span>
          <span v-else-if="row.userType === 3">普通用户</span>
          <span v-else-if="row.userType === 4">供应商</span>
          <span v-else>未知</span>
        </template>
      </el-table-column>
      <el-table-column label="手机号" width="130px">
        <template slot-scope="{row}">
          <span>{{ row.phone }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100px" align="center">
        <template slot-scope="{row}">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="审批状态" width="100px" align="center">
        <template slot-scope="{row}">
          <el-tag v-if="row.userType === 4" :type="row.approvalStatus === 1 ? 'success' : 'warning'">
            {{ row.approvalStatus === 1 ? '已审批' : '待审批' }}
          </el-tag>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="180px" align="center">
        <template slot-scope="{row}">
          <span>{{ row.createdAt }}</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="center" width="350" class-name="small-padding fixed-width">
        <template slot-scope="{row}">
          <el-button type="primary" size="mini" @click="handleUpdate(row)">
            编辑
          </el-button>
          <el-button size="mini" @click="handleChangePassword(row)">
            改密
          </el-button>
          <el-button
            :type="row.status === 1 ? 'danger' : 'success'"
            size="mini"
            @click="handleToggleStatus(row)"
          >
            {{ row.status === 1 ? '禁用' : '启用' }}
          </el-button>
          <el-button
            v-if="row.userType === 4 && row.approvalStatus === 0"
            type="warning"
            size="mini"
            @click="handleApprove(row)"
          >
            审批
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <pagination
      v-show="total>0"
      :total="total"
      :page.sync="listQuery.page"
      :limit.sync="listQuery.size"
      @pagination="getList"
    />

    <!-- 新增/编辑用户对话框 -->
    <el-dialog :title="textMap[dialogStatus]" :visible.sync="dialogFormVisible">
      <el-form
        ref="dataForm"
        :rules="rules"
        :model="temp"
        label-position="left"
        label-width="100px"
        style="width: 400px; margin-left:50px;"
      >
        <el-form-item v-if="dialogStatus==='create'" label="用户名" prop="username">
          <el-input v-model="temp.username" placeholder="请输入用户名" />
        </el-form-item>
        <el-form-item v-if="dialogStatus==='create'" label="密码" prop="password">
          <el-input v-model="temp.password" type="password" placeholder="请输入密码" />
        </el-form-item>
        <el-form-item v-if="dialogStatus==='create'" label="确认密码" prop="confirmPassword">
          <el-input v-model="temp.confirmPassword" type="password" placeholder="请再次输入密码" />
        </el-form-item>
        <el-form-item label="用户类型" prop="userType">
          <el-select v-model="temp.userType" placeholder="请选择用户类型" style="width: 100%">
            <el-option label="超级管理员" :value="1" />
            <el-option label="普通管理员" :value="2" />
            <el-option label="普通用户" :value="3" />
            <el-option label="供应商" :value="4" />
          </el-select>
        </el-form-item>
        <el-form-item label="真实姓名" prop="realName">
          <el-input v-model="temp.realName" placeholder="请输入真实姓名" />
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="temp.phone" placeholder="请输入手机号" />
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogFormVisible = false">
          取消
        </el-button>
        <el-button type="primary" @click="dialogStatus==='create'?createData():updateData()">
          确定
        </el-button>
      </div>
    </el-dialog>

    <!-- 修改密码对话框 -->
    <el-dialog title="修改密码" :visible.sync="passwordDialogVisible">
      <el-form
        ref="passwordForm"
        :rules="passwordRules"
        :model="passwordForm"
        label-position="left"
        label-width="100px"
        style="width: 400px; margin-left:50px;"
      >
        <el-form-item label="新密码" prop="newPassword">
          <el-input v-model="passwordForm.newPassword" type="password" placeholder="请输入新密码" />
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="passwordDialogVisible = false">
          取消
        </el-button>
        <el-button type="primary" @click="submitPassword">
          确定
        </el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { getUserList, createUser, updateUser, changePassword, toggleUserStatus, approveUser } from '@/api/user'
import Pagination from '@/components/Pagination'

export default {
  name: 'UserList',
  components: { Pagination },
  data() {
    const validatePass = (rule, value, callback) => {
      if (value === '') {
        callback(new Error('请输入密码'))
      } else if (value.length < 6) {
        callback(new Error('密码长度至少6位'))
      } else if (value.length > 100) {
        callback(new Error('密码长度不能超过100位'))
      } else {
        if (this.temp.confirmPassword !== '') {
          this.$refs.dataForm.validateField('confirmPassword')
        }
        callback()
      }
    }
    const validateConfirmPass = (rule, value, callback) => {
      if (value === '') {
        callback(new Error('请再次输入密码'))
      } else if (value !== this.temp.password) {
        callback(new Error('两次输入密码不一致!'))
      } else {
        callback()
      }
    }
    const validateNewPassword = (rule, value, callback) => {
      if (value === '') {
        callback(new Error('请输入新密码'))
      } else if (value.length < 6) {
        callback(new Error('密码长度至少6位'))
      } else if (value.length > 100) {
        callback(new Error('密码长度不能超过100位'))
      } else {
        callback()
      }
    }
    const validatePhone = (rule, value, callback) => {
      if (value === '') {
        callback(new Error('请输入手机号'))
      } else if (!/^\d{11}$/.test(value)) {
        callback(new Error('请输入11位数字的手机号'))
      } else {
        callback()
      }
    }

    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 20,
        keyword: ''
      },
      temp: {
        id: undefined,
        username: '',
        password: '',
        confirmPassword: '',
        userType: 3,
        realName: '',
        phone: ''
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑用户',
        create: '新增用户'
      },
      rules: {
        username: [{ required: true, message: '用户名必填', trigger: 'blur' }],
        password: [{ required: true, validator: validatePass, trigger: 'blur' }],
        confirmPassword: [{ required: true, validator: validateConfirmPass, trigger: 'blur' }],
        userType: [{ required: true, message: '请选择用户类型', trigger: 'change' }],
        realName: [{ required: true, message: '真实姓名必填', trigger: 'blur' }],
        phone: [{ required: true, validator: validatePhone, trigger: 'blur' }]
      },
      passwordDialogVisible: false,
      passwordForm: {
        id: undefined,
        newPassword: ''
      },
      passwordRules: {
        newPassword: [{ required: true, validator: validateNewPassword, trigger: 'blur' }]
      }
    }
  },
  created() {
    this.getList()
  },
  methods: {
    getList() {
      this.listLoading = true
      getUserList(this.listQuery).then(response => {
        this.list = response.list
        this.total = response.total
        this.listLoading = false
      }).catch(error => {
        this.listLoading = false
        this.$message({
          message: error.message || '加载列表失败',
          type: 'error'
        })
      })
    },
    handleFilter() {
      this.listQuery.page = 1
      this.getList()
    },
    resetTemp() {
      this.temp = {
        id: undefined,
        username: '',
        password: '',
        confirmPassword: '',
        userType: 3,
        realName: '',
        phone: ''
      }
    },
    handleCreate() {
      this.resetTemp()
      this.dialogStatus = 'create'
      this.dialogFormVisible = true
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    createData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          createUser(this.temp).then(() => {
            this.dialogFormVisible = false
            this.$message({
              message: '创建成功',
              type: 'success'
            })
            this.getList()
          }).catch(error => {
            this.$message({
              message: error.message || '创建失败',
              type: 'error'
            })
          })
        }
      })
    },
    handleUpdate(row) {
      this.temp = Object.assign({}, row)
      this.dialogStatus = 'update'
      this.dialogFormVisible = true
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    updateData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          updateUser(this.temp).then(() => {
            this.dialogFormVisible = false
            this.$message({
              message: '更新成功',
              type: 'success'
            })
            this.getList()
          }).catch(error => {
            this.$message({
              message: error.message || '更新失败',
              type: 'error'
            })
          })
        }
      })
    },
    handleChangePassword(row) {
      this.passwordForm = {
        id: row.id,
        newPassword: ''
      }
      this.passwordDialogVisible = true
      this.$nextTick(() => {
        this.$refs['passwordForm'].clearValidate()
      })
    },
    submitPassword() {
      this.$refs['passwordForm'].validate((valid) => {
        if (valid) {
          changePassword(this.passwordForm).then(() => {
            this.passwordDialogVisible = false
            this.$message({
              message: '密码修改成功',
              type: 'success'
            })
          }).catch(error => {
            this.$message({
              message: error.message || '密码修改失败',
              type: 'error'
            })
          })
        }
      })
    },
    handleToggleStatus(row) {
      const status = row.status === 1 ? 0 : 1
      const text = status === 1 ? '启用' : '禁用'
      this.$confirm(`确定要${text}该用户吗？`, '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        toggleUserStatus({ id: row.id, status }).then(() => {
          this.$message({
            message: `用户已${text}`,
            type: 'success'
          })
          this.getList()
        }).catch(error => {
          this.$message({
            message: error.message || `${text}失败`,
            type: 'error'
          })
        })
      })
    },
    handleApprove(row) {
      this.$confirm('确定要审批通过该用户吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        approveUser({ id: row.id }).then(() => {
          this.$message({
            message: '审批成功',
            type: 'success'
          })
          this.getList()
        }).catch(error => {
          this.$message({
            message: error.message || '审批失败',
            type: 'error'
          })
        })
      })
    }
  }
}
</script>

<style lang="scss" scoped>
@import "@/styles/mixins.scss";

::v-deep .el-table td .cell {
  line-height: 40px;
}

// 移动端过滤区适配
@include mobile {
  .filter-container {
    .el-input,
    .el-select {
      width: 100% !important;
      margin-bottom: 10px;
    }

    .filter-item {
      width: 100%;
      margin-left: 0 !important;
      margin-bottom: 10px;

      &:last-child {
        margin-bottom: 0;
      }
    }

    .el-button {
      width: 100%;
    }
  }
}

// 移动端表格适配
@include mobile {
  .el-table {
    font-size: 12px;

    ::v-deep .el-table__header th,
    ::v-deep .el-table__body td {
      padding: 6px 0;

      .cell {
        line-height: 32px;
      }
    }

    // 隐藏部分非核心列
    ::v-deep .el-table__header th:nth-child(5),  // 联系方式
    ::v-deep .el-table__body td:nth-child(5) {
      display: none;
    }
  }
}

// 平板适配
@include tablet {
  .el-table {
    font-size: 13px;
  }
}

// 移动端对话框适配
@include mobile {
  ::v-deep .el-dialog {
    width: 95% !important;
    margin-top: 5vh !important;

    .el-dialog__body {
      max-height: 70vh;
      overflow-y: auto;
      padding: 15px;
    }

    .el-form-item__label {
      font-size: 14px;
    }

    .el-input__inner {
      font-size: 14px;
    }
  }

  .dialog-footer {
    .el-button {
      width: 100%;
      margin-left: 0 !important;
      margin-bottom: 10px;

      &:last-child {
        margin-bottom: 0;
      }
    }
  }
}
</style>

