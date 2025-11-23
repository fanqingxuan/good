<template>
  <div class="app-container">
    <div class="filter-container">
      <el-input
        v-model="listQuery.keyword"
        placeholder="搜索产品名称/首字母/编号"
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
        新增产品
      </el-button>
      <el-button
        class="filter-item"
        type="success"
        icon="el-icon-upload2"
        @click="handleImport"
      >
        导入产品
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
      <el-table-column label="产品名称" min-width="150px">
        <template slot-scope="{row}">
          <span>{{ row.name }}</span>
        </template>
      </el-table-column>
      <el-table-column label="首字母" width="100px">
        <template slot-scope="{row}">
          <span>{{ row.pinyin }}</span>
        </template>
      </el-table-column>
      <el-table-column label="产品编号" width="120px">
        <template slot-scope="{row}">
          <span>{{ row.code }}</span>
        </template>
      </el-table-column>
      <el-table-column label="单位" width="80px">
        <template slot-scope="{row}">
          <span>{{ row.unitName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="规格型号" min-width="150px">
        <template slot-scope="{row}">
          <span>{{ row.spec }}</span>
        </template>
      </el-table-column>
      <el-table-column label="含税价格" width="100px">
        <template slot-scope="{row}">
          <span>¥{{ row.taxPrice }}</span>
        </template>
      </el-table-column>
      <el-table-column label="安装单价" width="100px">
        <template slot-scope="{row}">
          <span>¥{{ row.installPrice }}</span>
        </template>
      </el-table-column>
      <el-table-column label="工时(h)" width="80px">
        <template slot-scope="{row}">
          <span>{{ row.workHours }}</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="center" width="230" class-name="small-padding fixed-width">
        <template slot-scope="{row}">
          <el-button type="primary" size="mini" @click="handleUpdate(row)">
            编辑
          </el-button>
          <el-button size="mini" type="danger" @click="handleDelete(row)">
            删除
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

    <el-dialog :title="textMap[dialogStatus]" :visible.sync="dialogFormVisible" width="700px">
      <el-form
        ref="dataForm"
        :rules="rules"
        :model="temp"
        label-position="left"
        label-width="120px"
      >
        <el-form-item label="产品名称" prop="name">
          <el-input v-model="temp.name" placeholder="请输入产品名称" />
        </el-form-item>
        <el-form-item label="产品编号" prop="code">
          <el-input v-model="temp.code" placeholder="请输入产品编号" />
        </el-form-item>
        <el-form-item label="单位" prop="unitId">
          <el-select
            v-model="temp.unitId"
            placeholder="请选择单位"
            style="width: 100%"
            filterable
            allow-create
            default-first-option
          >
            <el-option
              v-for="item in unitOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="规格型号">
          <el-input v-model="temp.spec" placeholder="请输入规格型号" />
        </el-form-item>
        <el-form-item label="含税价格">
          <el-input-number v-model="temp.taxPrice" :precision="2" :step="0.1" :min="0" />
        </el-form-item>
        <el-form-item label="税点(%)">
          <el-input-number v-model="temp.taxRate" :precision="2" :step="0.1" :min="0" :max="100" />
        </el-form-item>
        <el-form-item label="安装单价">
          <el-input-number v-model="temp.installPrice" :precision="2" :step="0.1" :min="0" />
        </el-form-item>
        <el-form-item label="工时(小时)">
          <el-input-number v-model="temp.workHours" :precision="2" :step="0.1" :min="0" />
        </el-form-item>

        <!-- 自定义属性 -->
        <div v-if="customAttrs.length > 0" style="border-top: 1px solid #eee; padding-top: 20px; margin-top: 10px;">
          <h4 style="margin-bottom: 15px; color: #606266;">自定义属性</h4>
          <el-form-item
            v-for="attr in customAttrs"
            :key="attr.id"
            :label="attr.attrName"
            :required="attr.isRequired === 1"
          >
            <!-- 单行文本 -->
            <el-input
              v-if="attr.attrType === 'text'"
              v-model="customAttrValues[attr.id]"
              :placeholder="'请输入' + attr.attrName"
            />
            <!-- 多行文本 -->
            <el-input
              v-else-if="attr.attrType === 'textarea'"
              v-model="customAttrValues[attr.id]"
              type="textarea"
              :rows="3"
              :placeholder="'请输入' + attr.attrName"
            />
            <!-- 单选 -->
            <el-radio-group
              v-else-if="attr.attrType === 'radio'"
              v-model="customAttrValues[attr.id]"
            >
              <el-radio
                v-for="option in parseOptions(attr.options)"
                :key="option"
                :label="option"
              >
                {{ option }}
              </el-radio>
            </el-radio-group>
            <!-- 下拉选择 -->
            <el-select
              v-else-if="attr.attrType === 'select'"
              v-model="customAttrValues[attr.id]"
              placeholder="请选择"
              style="width: 100%"
            >
              <el-option
                v-for="option in parseOptions(attr.options)"
                :key="option"
                :label="option"
                :value="option"
              />
            </el-select>
            <!-- 日期 -->
            <el-date-picker
              v-else-if="attr.attrType === 'date'"
              v-model="customAttrValues[attr.id]"
              type="date"
              placeholder="请选择日期"
              value-format="yyyy-MM-dd"
              style="width: 100%"
            />
            <!-- 时间 -->
            <el-time-picker
              v-else-if="attr.attrType === 'time'"
              v-model="customAttrValues[attr.id]"
              placeholder="请选择时间"
              value-format="HH:mm:ss"
              style="width: 100%"
            />
            <!-- 日期时间 -->
            <el-date-picker
              v-else-if="attr.attrType === 'datetime'"
              v-model="customAttrValues[attr.id]"
              type="datetime"
              placeholder="请选择日期时间"
              value-format="yyyy-MM-dd HH:mm:ss"
              style="width: 100%"
            />
            <!-- 数字 -->
            <el-input-number
              v-else-if="attr.attrType === 'number'"
              v-model="customAttrValues[attr.id]"
              :precision="2"
              style="width: 100%"
            />
          </el-form-item>
        </div>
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

    <!-- 导入对话框 -->
    <el-dialog title="导入产品" :visible.sync="importDialogVisible" width="600px">
      <div style="margin-bottom: 20px;">
        <el-alert
          title="导入说明"
          type="info"
          :closable="false"
          style="margin-bottom: 15px;"
        >
          <div slot="title">
            <div>1. 请先下载最新的导入模板</div>
            <div>2. 模板列和顺序不能修改，自定义属性会根据系统配置动态生成</div>
            <div>3. 第一列"产品ID"为空则新增，填写则更新</div>
            <div>4. 产品名称必填且系统内唯一</div>
            <div>5. 单位需填写系统中存在的单位名称</div>
            <div>6. 所有错误会一次性显示，修正后再导入</div>
          </div>
        </el-alert>
        <el-button
          type="primary"
          icon="el-icon-download"
          @click="handleDownloadTemplate"
          style="width: 100%;"
        >
          下载导入模板
        </el-button>
      </div>

      <el-upload
        ref="upload"
        class="upload-demo"
        drag
        action="#"
        :auto-upload="false"
        :on-change="handleFileChange"
        :file-list="fileList"
        :limit="1"
        accept=".xlsx,.xls"
      >
        <i class="el-icon-upload" />
        <div class="el-upload__text">将Excel文件拖到此处，或<em>点击上传</em></div>
        <div class="el-upload__tip" slot="tip">只能上传 xlsx/xls 文件</div>
      </el-upload>

      <!-- 导入结果 -->
      <div v-if="importResult" style="margin-top: 20px;">
        <el-alert
          :title="`导入完成：成功 ${importResult.successCount} 条，失败 ${importResult.failCount} 条`"
          :type="importResult.failCount > 0 ? 'warning' : 'success'"
          :closable="false"
        />
        <div v-if="importResult.errors && importResult.errors.length > 0" style="margin-top: 10px; max-height: 300px; overflow-y: auto;">
          <el-tag
            v-for="(error, index) in importResult.errors"
            :key="index"
            type="danger"
            style="margin: 5px; display: block;"
          >
            {{ error }}
          </el-tag>
        </div>
      </div>

      <div slot="footer" class="dialog-footer">
        <el-button @click="closeImportDialog">
          取消
        </el-button>
        <el-button
          type="primary"
          :loading="importLoading"
          :disabled="fileList.length === 0"
          @click="handleUpload"
        >
          开始导入
        </el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { getProductList, createProduct, updateProduct, deleteProduct, getProductDetail, downloadTemplate, importProduct } from '@/api/product'
import { getCustomAttrList } from '@/api/custom-attr'
import { getUnitList } from '@/api/unit'
import Pagination from '@/components/Pagination'

export default {
  name: 'ProductList',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 20,
        keyword: ''
      },
      unitOptions: [],
      customAttrs: [],
      customAttrValues: {},
      temp: {
        id: undefined,
        name: '',
        code: '',
        unitId: undefined,
        spec: '',
        taxPrice: 0,
        taxRate: 0.13,
        installPrice: 0,
        workHours: 0,
        customAttrs: []
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑产品',
        create: '新增产品'
      },
      rules: {
        name: [{ required: true, message: '产品名称必填', trigger: 'blur' }],
        unitId: [{ required: true, message: '请选择单位', trigger: 'change' }]
      },
      importDialogVisible: false,
      importLoading: false,
      fileList: [],
      importResult: null
    }
  },
  created() {
    this.getList()
    this.getUnitOptions()
  },
  methods: {
    getList() {
      this.listLoading = true
      getProductList(this.listQuery).then(response => {
        this.list = response.list
        this.total = response.total
        this.listLoading = false
      })
    },
    getUnitOptions() {
      getUnitList({ page: 1, size: 100 }).then(response => {
        this.unitOptions = response.list
      })
    },
    handleFilter() {
      this.listQuery.page = 1
      this.getList()
    },
    resetTemp() {
      this.temp = {
        id: undefined,
        name: '',
        code: '',
        unitId: undefined,
        spec: '',
        taxPrice: 0,
        taxRate: 0.13,
        installPrice: 0,
        workHours: 0,
        customAttrs: []
      }
      this.customAttrs = []
      this.customAttrValues = {}
    },
    async loadCustomAttrs() {
      // 加载所有自定义属性
      try {
        const response = await getCustomAttrList({ page: 1, size: 100 })
        this.customAttrs = response.list || []
        // 清空之前的自定义属性值
        this.customAttrValues = {}
        // 设置默认值
        this.customAttrs.forEach(attr => {
          if (attr.defaultValue) {
            this.$set(this.customAttrValues, attr.id, attr.defaultValue)
          }
        })
      } catch (error) {
        console.error('加载自定义属性失败:', error)
      }
    },
    parseOptions(options) {
      if (!options) return []
      return options.split('|').map(opt => opt.trim()).filter(opt => opt)
    },
    handleCreate() {
      this.resetTemp()
      this.dialogStatus = 'create'
      this.dialogFormVisible = true
      this.loadCustomAttrs()
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    createData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          // 组装自定义属性数据
          const customAttrs = []
          for (const attrId in this.customAttrValues) {
            const value = this.customAttrValues[attrId]
            if (value !== undefined && value !== '') {
              customAttrs.push({
                attrId: parseInt(attrId),
                attrValue: String(value)
              })
            }
          }
          this.temp.customAttrs = customAttrs

          createProduct(this.temp).then(() => {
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
    async handleUpdate(row) {
      this.temp = Object.assign({}, row)
      this.dialogStatus = 'update'

      // 加载产品详情（包含自定义属性值）
      try {
        const response = await getProductDetail({ id: row.id })
        this.temp = Object.assign({}, response)

        // 加载所有自定义属性定义
        const attrResponse = await getCustomAttrList({ page: 1, size: 100 })
        this.customAttrs = attrResponse.list || []

        // 填充自定义属性值
        this.customAttrValues = {}
        if (response.customAttrs && response.customAttrs.length > 0) {
          response.customAttrs.forEach(attr => {
            this.$set(this.customAttrValues, attr.attrId, attr.attrValue)
          })
        }
      } catch (error) {
        console.error('加载产品详情失败:', error)
      }

      this.dialogFormVisible = true
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    updateData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          // 组装自定义属性数据
          const customAttrs = []
          for (const attrId in this.customAttrValues) {
            const value = this.customAttrValues[attrId]
            if (value !== undefined && value !== '') {
              customAttrs.push({
                attrId: parseInt(attrId),
                attrValue: String(value)
              })
            }
          }
          this.temp.customAttrs = customAttrs

          updateProduct(this.temp).then(() => {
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
    handleDelete(row) {
      this.$confirm('确定要删除该产品吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteProduct({ id: row.id }).then(() => {
          this.$message({
            message: '删除成功',
            type: 'success'
          })
          this.getList()
        }).catch(error => {
          this.$message({
            message: error.message || '删除失败',
            type: 'error'
          })
        })
      })
    },
    // 导入相关方法
    handleImport() {
      this.importDialogVisible = true
      this.fileList = []
      this.importResult = null
    },
    handleDownloadTemplate() {
      downloadTemplate().then(response => {
        const blob = new Blob([response], {
          type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
        })
        const link = document.createElement('a')
        link.href = window.URL.createObjectURL(blob)
        link.download = 'product_import_template.xlsx'
        link.click()
        window.URL.revokeObjectURL(link.href)
        this.$message({
          message: '模板下载成功',
          type: 'success'
        })
      }).catch(error => {
        console.error('下载模板失败:', error)
        this.$message({
          message: '模板下载失败',
          type: 'error'
        })
      })
    },
    handleFileChange(file, fileList) {
      this.fileList = fileList
      this.importResult = null
    },
    handleUpload() {
      if (this.fileList.length === 0) {
        this.$message({
          message: '请选择要上传的文件',
          type: 'warning'
        })
        return
      }

      const formData = new FormData()
      formData.append('file', this.fileList[0].raw)

      this.importLoading = true
      importProduct(formData).then(response => {
        this.importResult = response
        this.importLoading = false

        // 由于采用事务机制，要么全部成功，要么全部失败
        if (response.successCount > 0 && response.failCount === 0) {
          // 全部成功
          this.$message({
            message: `导入成功！共导入 ${response.successCount} 条数据`,
            type: 'success',
            duration: 3000
          })
          // 延迟关闭对话框，让用户看到成功消息
          setTimeout(() => {
            this.closeImportDialog()
          }, 1500)
          // 刷新列表
          this.getList()
        } else {
          // 导入失败（事务回滚，无数据导入）
          this.$message({
            message: response.errors && response.errors.length > 0
              ? response.errors[0]
              : '导入失败，请检查数据格式',
            type: 'error',
            duration: 5000
          })
        }
      }).catch(error => {
        console.error('导入失败:', error)
        this.importLoading = false
        this.importResult = null
        this.$message({
          message: error.message || '导入失败',
          type: 'error'
        })
      })
    },
    closeImportDialog() {
      this.importDialogVisible = false
      this.fileList = []
      this.importResult = null
      if (this.$refs.upload) {
        this.$refs.upload.clearFiles()
      }
    }
  }
}
</script>

<style lang="scss" scoped>
@import "@/styles/mixins.scss";

// 移动端过滤区适配
@include mobile {
  .filter-container {
    .el-input {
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

// 移动端表格横向滚动
@include mobile-tablet {
  .el-table {
    font-size: 13px;

    ::v-deep .el-table__header th,
    ::v-deep .el-table__body td {
      padding: 8px 0;
    }
  }

  // 在小屏幕上隐藏一些非必要列
  @include mobile {
    ::v-deep .el-table__header th:nth-child(3),
    ::v-deep .el-table__body td:nth-child(3) {
      // 隐藏首字母列
      display: none;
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

// 平板适配
@include tablet {
  .filter-container {
    .el-input {
      width: 250px !important;
    }
  }
}
</style>
