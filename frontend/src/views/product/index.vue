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
      <el-select
        v-model="listQuery.category"
        placeholder="选择分类"
        clearable
        style="width: 150px"
        class="filter-item"
      >
        <el-option
          v-for="item in categoryOptions"
          :key="item.id"
          :label="item.name"
          :value="item.id"
        />
      </el-select>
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
      <el-table-column label="分类" width="120px">
        <template slot-scope="{row}">
          <span>{{ row.categoryName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="单位" width="80px">
        <template slot-scope="{row}">
          <span>{{ row.unitName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="规格" min-width="150px">
        <template slot-scope="{row}">
          <span>{{ row.spec }}</span>
        </template>
      </el-table-column>
      <el-table-column label="含税价格" width="100px">
        <template slot-scope="{row}">
          <span>¥{{ row.taxPrice }}</span>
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
        <el-form-item label="产品分类" prop="categoryId">
          <el-select v-model="temp.categoryId" placeholder="请选择分类" style="width: 100%" @change="handleCategoryChange">
            <el-option
              v-for="item in categoryOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="产品名称" prop="name">
          <el-input v-model="temp.name" placeholder="请输入产品名称" />
        </el-form-item>
        <el-form-item label="产品编号" prop="code">
          <el-input v-model="temp.code" placeholder="请输入产品编号" />
        </el-form-item>
        <el-form-item label="单位" prop="unitId">
          <el-select v-model="temp.unitId" placeholder="请选择单位" style="width: 100%">
            <el-option
              v-for="item in unitOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="规格">
          <el-input v-model="temp.spec" placeholder="请输入规格" />
        </el-form-item>
        <el-form-item label="含税价格">
          <el-input-number v-model="temp.taxPrice" :precision="2" :step="0.1" :min="0" />
        </el-form-item>
        <el-form-item label="税点(%)">
          <el-input-number v-model="temp.taxRate" :precision="2" :step="0.1" :min="0" :max="100" />
        </el-form-item>
        <el-form-item label="工时(小时)">
          <el-input-number v-model="temp.workHours" :precision="2" :step="0.1" :min="0" />
        </el-form-item>

        <!-- 动态自定义属性 -->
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
  </div>
</template>

<script>
import { getProductList, createProduct, updateProduct, deleteProduct, getProductDetail } from '@/api/product'
import { getCategoryList } from '@/api/category'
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
        keyword: '',
        category: undefined
      },
      categoryOptions: [],
      unitOptions: [],
      customAttrs: [],
      customAttrValues: {},
      temp: {
        id: undefined,
        name: '',
        code: '',
        categoryId: undefined,
        unitId: undefined,
        spec: '',
        taxPrice: 0,
        taxRate: 0.13,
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
        categoryId: [{ required: true, message: '请选择分类', trigger: 'change' }],
        unitId: [{ required: true, message: '请选择单位', trigger: 'change' }]
      }
    }
  },
  created() {
    this.getList()
    this.getCategoryOptions()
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
    getCategoryOptions() {
      getCategoryList({ page: 1, size: 100 }).then(response => {
        this.categoryOptions = response.list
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
        categoryId: undefined,
        unitId: undefined,
        spec: '',
        taxPrice: 0,
        taxRate: 0.13,
        workHours: 0,
        customAttrs: []
      }
      this.customAttrs = []
      this.customAttrValues = {}
    },
    async handleCategoryChange(categoryId) {
      if (categoryId) {
        // 加载该分类的自定义属性
        try {
          const response = await getCustomAttrList({ page: 1, size: 100, categoryId: categoryId })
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
      } else {
        this.customAttrs = []
        this.customAttrValues = {}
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

        // 加载该分类的自定义属性定义
        if (this.temp.categoryId) {
          const attrResponse = await getCustomAttrList({ page: 1, size: 100, categoryId: this.temp.categoryId })
          this.customAttrs = attrResponse.list || []

          // 填充自定义属性值
          this.customAttrValues = {}
          if (response.customAttrs && response.customAttrs.length > 0) {
            response.customAttrs.forEach(attr => {
              this.$set(this.customAttrValues, attr.attrId, attr.attrValue)
            })
          }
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
        })
      })
    }
  }
}
</script>
