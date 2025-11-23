<template>
  <div class="app-container">
    <div class="page-header">
      <div class="header-content">
        <h2 class="page-title">
          <i class="el-icon-folder"></i>
          分类管理
        </h2>
        <p class="page-description">管理和维护产品分类信息</p>
      </div>
      <el-button
        type="primary"
        icon="el-icon-plus"
        @click="handleCreate"
      >
        新增分类
      </el-button>
    </div>

    <el-table
      v-loading="listLoading"
      :data="list"
      border
      fit
      highlight-current-row
      style="width: 100%;"
      class="custom-table"
    >
      <el-table-column label="ID" prop="id" align="center" width="80">
        <template slot-scope="{row}">
          <span class="id-badge">{{ row.id }}</span>
        </template>
      </el-table-column>
      <el-table-column label="分类名称" min-width="150px">
        <template slot-scope="{row}">
          <div class="name-cell">
            <i class="el-icon-folder-opened"></i>
            <span>{{ row.name }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="180px" align="center">
        <template slot-scope="{row}">
          <div class="time-cell">
            <i class="el-icon-time"></i>
            <span>{{ row.createdAt }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="center" width="200" fixed="right">
        <template slot-scope="{row}">
          <div class="action-buttons">
            <el-button
              type="primary"
              size="small"
              icon="el-icon-edit"
              @click="handleUpdate(row)"
            >
              编辑
            </el-button>
            <el-button
              size="small"
              type="danger"
              icon="el-icon-delete"
              @click="handleDelete(row)"
            >
              删除
            </el-button>
          </div>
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

    <el-dialog
      :title="textMap[dialogStatus]"
      :visible.sync="dialogFormVisible"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form
        ref="dataForm"
        :rules="rules"
        :model="temp"
        label-position="top"
        class="dialog-form"
      >
        <el-form-item label="分类名称" prop="name">
          <el-input
            v-model="temp.name"
            placeholder="请输入分类名称"
            prefix-icon="el-icon-folder"
          />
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
  </div>
</template>

<script>
import { getCategoryList, createCategory, updateCategory, deleteCategory } from '@/api/category'
import Pagination from '@/components/Pagination'

export default {
  name: 'CategoryList',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 20
      },
      temp: {
        id: undefined,
        name: ''
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑分类',
        create: '新增分类'
      },
      rules: {
        name: [{ required: true, message: '分类名称必填', trigger: 'blur' }]
      }
    }
  },
  created() {
    this.getList()
  },
  methods: {
    getList() {
      this.listLoading = true
      getCategoryList(this.listQuery).then(response => {
        this.list = response.list
        this.total = response.total
        this.listLoading = false
      })
    },
    resetTemp() {
      this.temp = {
        id: undefined,
        name: ''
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
          createCategory(this.temp).then(() => {
            this.dialogFormVisible = false
            this.$message({
              message: '创建成功',
              type: 'success'
            })
            this.getList()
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
          updateCategory(this.temp).then(() => {
            this.dialogFormVisible = false
            this.$message({
              message: '更新成功',
              type: 'success'
            })
            this.getList()
          })
        }
      })
    },
    handleDelete(row) {
      this.$confirm('确定要删除该分类吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteCategory({ id: row.id }).then(() => {
          this.$message({
            message: '删除成功',
            type: 'success'
          })
          this.getList()
        })
      })
    }
  }
}
</script>

<style lang="scss" scoped>
@import '@/styles/variables.scss';
@import '@/styles/mixins.scss';

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  padding-bottom: 20px;
  border-bottom: 2px solid $border-extra-light;

  .header-content {
    .page-title {
      font-size: 24px;
      font-weight: 600;
      color: $text-primary;
      margin: 0 0 8px 0;
      display: flex;
      align-items: center;
      gap: 10px;

      i {
        font-size: 26px;
        color: $primary-color;
      }
    }

    .page-description {
      font-size: 14px;
      color: $text-secondary;
      margin: 0;
    }
  }
}

.custom-table {
  margin-bottom: 20px;

  .id-badge {
    display: inline-block;
    padding: 4px 12px;
    background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
    color: white;
    border-radius: 12px;
    font-size: 13px;
    font-weight: 600;
  }

  .name-cell {
    display: flex;
    align-items: center;
    gap: 8px;

    i {
      font-size: 16px;
      color: $primary-color;
    }

    span {
      font-weight: 500;
    }
  }

  .time-cell {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    color: $text-secondary;

    i {
      font-size: 14px;
    }
  }

  .action-buttons {
    display: flex;
    gap: 8px;
    justify-content: center;
  }
}

.dialog-form {
  ::v-deep .el-form-item__label {
    font-weight: 600;
    color: $text-primary;
  }
}

// 移动端页面头部适配
@include mobile {
  .page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;

    .header-content {
      .page-title {
        font-size: 20px;

        i {
          font-size: 22px;
        }
      }

      .page-description {
        font-size: 13px;
      }
    }

    .el-button {
      width: 100%;
    }
  }
}

// 移动端表格适配
@include mobile {
  .custom-table {
    .el-table {
      font-size: 12px;

      ::v-deep .el-table__header th,
      ::v-deep .el-table__body td {
        padding: 6px 0;
      }

      // 隐藏创建时间列
      ::v-deep .el-table__header th:nth-child(3),
      ::v-deep .el-table__body td:nth-child(3) {
        display: none;
      }
    }

    .action-buttons {
      flex-direction: column;
      gap: 5px;

      .el-button {
        width: 100%;
        margin-left: 0 !important;
      }
    }

    .id-badge {
      padding: 2px 8px;
      font-size: 12px;
    }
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

    .el-input__inner,
    .el-textarea__inner {
      font-size: 14px;
    }
  }
}
</style>

