<template>
  <div class="app-container">
    <div class="filter-container">
      <el-date-picker
        v-model="dateRange"
        type="daterange"
        range-separator="至"
        start-placeholder="开始时间"
        end-placeholder="结束时间"
        class="filter-item"
        style="width: 340px"
        value-format="yyyy-MM-dd"
      />
      <el-select
        v-model="listQuery.status"
        placeholder="状态"
        clearable
        style="width: 120px"
        class="filter-item"
      >
        <el-option label="有效" :value="1" />
        <el-option label="已废弃" :value="0" />
      </el-select>
      <el-input
        v-model="listQuery.orderNo"
        placeholder="报价单号"
        style="width: 150px;"
        class="filter-item"
      />
      <el-input
        v-model="listQuery.keyword"
        placeholder="产品关键字"
        style="width: 150px;"
        class="filter-item"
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
        type="primary"
        icon="el-icon-plus"
        @click="handleCreate"
      >
        新增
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
      <el-table-column label="报价单号" min-width="180px">
        <template slot-scope="{row}">
          <span class="link-type" @click="handleDetail(row)">{{ row.orderNo }}</span>
        </template>
      </el-table-column>
      <el-table-column label="创建人" width="100px">
        <template slot-scope="{row}">
          <span>{{ row.createdByName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="160px" align="center">
        <template slot-scope="{row}">
          <span>{{ row.createdAt }}</span>
        </template>
      </el-table-column>
      <el-table-column label="备注" min-width="120px">
        <template slot-scope="{row}">
          <span>{{ row.remark }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="80px" align="center">
        <template slot-scope="{row}">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '有效' : '已废弃' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="总工时(h)" width="100px" align="center">
        <template slot-scope="{row}">
          <span>{{ row.totalWorkHours || 0 }}</span>
        </template>
      </el-table-column>
      <el-table-column label="总金额(¥)" width="120px" align="center">
        <template slot-scope="{row}">
          <span>{{ (row.totalAmount || 0).toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="废弃人" width="100px">
        <template slot-scope="{row}">
          <span>{{ row.abandonedByName || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="废弃时间" width="160px" align="center">
        <template slot-scope="{row}">
          <span>{{ row.abandonedAt || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="center" width="260" class-name="small-padding fixed-width">
        <template slot-scope="{row}">
          <el-button v-if="row.status === 1" type="primary" size="mini" @click="handleUpdate(row)">
            编辑
          </el-button>
          <el-button v-if="row.status === 1" size="mini" type="danger" @click="handleAbandon(row)">
            废弃
          </el-button>
          <el-button size="mini" type="success" @click="handleExport(row)">
            导出明细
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

    <!-- 新增/编辑报价单对话框 -->
    <el-dialog :title="textMap[dialogStatus]" :visible.sync="dialogFormVisible" width="900px">
      <el-form ref="dataForm" :rules="rules" :model="temp" label-width="100px">
        <!-- 报价单基本信息 -->
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="单号">
              <span>{{ temp.orderNo || '保存后自动生成' }}</span>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="创建人">
              <span>{{ currentUserName }}</span>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="创建时间">
              <span>{{ temp.createdAt || currentDateTime }}</span>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="总工时">
              <span>{{ totalWorkHours }} 小时</span>
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注">
          <el-input v-model="temp.remark" type="textarea" :rows="2" placeholder="请输入备注" />
        </el-form-item>
        <el-form-item label="报价单明细">
          <el-button type="primary" size="small" icon="el-icon-plus" @click="handleAddItem">添加产品</el-button>
          <div style="max-height: 400px; overflow-y: auto; margin-top: 10px;">
            <el-table :data="temp.items" border style="width: 100%;">
              <el-table-column label="产品名称" width="200">
                <template slot-scope="{row, $index}">
                  <el-select
                    v-model="row.productId"
                    filterable
                    remote
                    reserve-keyword
                    placeholder="请输入产品名称搜索"
                    :remote-method="remoteSearchProduct"
                    :loading="productSearchLoading"
                    @change="handleProductChange($index)"
                  >
                    <el-option
                      v-for="item in productOptions"
                      :key="item.id"
                      :label="item.name"
                      :value="item.id"
                    />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="产品编号" width="120">
                <template slot-scope="{row}">
                  {{ row.productCode }}
                </template>
              </el-table-column>
              <el-table-column label="规格" width="120">
                <template slot-scope="{row}">
                  {{ row.spec }}
                </template>
              </el-table-column>
              <el-table-column label="数量" width="120">
                <template slot-scope="{row}">
                  <el-input
                    v-model.number="row.quantity"
                    type="number"
                    :min="1"
                    size="small"
                    style="width: 80px;"
                    @blur="handleQuantityBlur(row)"
                    @change="calculateWorkHours"
                  />
                </template>
              </el-table-column>
              <el-table-column label="单价" width="100">
                <template slot-scope="{row}">
                  ¥{{ row.unitPrice }}
                </template>
              </el-table-column>
              <el-table-column label="工时" width="80">
                <template slot-scope="{row}">
                  {{ row.workHours || 0 }}
                </template>
              </el-table-column>
              <el-table-column label="操作" width="100">
                <template slot-scope="{$index}">
                  <el-button type="danger" size="mini" @click="handleRemoveItem($index)">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogFormVisible = false">取消</el-button>
        <el-button type="primary" @click="dialogStatus==='create'?createData():updateData()">确定</el-button>
      </div>
    </el-dialog>

    <!-- 报价单详情对话框 -->
    <el-dialog title="报价单详情" :visible.sync="detailDialogVisible" width="800px">
      <div v-if="orderDetail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="报价单号">{{ orderDetail.orderNo }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="orderDetail.status === 1 ? 'success' : 'info'">
              {{ orderDetail.status === 1 ? '有效' : '已废弃' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="创建人">{{ orderDetail.createdByName }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ orderDetail.createdAt }}</el-descriptions-item>
          <el-descriptions-item label="总工时">{{ orderDetail.totalWorkHours || 0 }} 小时</el-descriptions-item>
          <el-descriptions-item label="备注">{{ orderDetail.remark }}</el-descriptions-item>
        </el-descriptions>

        <h4 style="margin-top: 20px;">报价单明细</h4>
        <el-table :data="orderDetail.items" border style="width: 100%; margin-top: 10px">
          <el-table-column prop="productName" label="产品名称" width="150">
            <template slot-scope="{row}">
              <span class="link-type" @click="handleProductDetail(row.productId)">{{ row.productName }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="productCode" label="产品编号" width="120" />
          <el-table-column prop="categoryName" label="分类" width="100" />
          <el-table-column prop="spec" label="规格" width="100" />
          <el-table-column prop="quantity" label="数量" width="80" />
          <el-table-column prop="unitPrice" label="单价" width="100">
            <template slot-scope="{row}">
              ¥{{ row.unitPrice }}
            </template>
          </el-table-column>
          <el-table-column prop="workHoursTotal" label="工时合计" width="100" />
        </el-table>
      </div>
    </el-dialog>

    <!-- 产品详情对话框 -->
    <el-dialog title="产品详情" :visible.sync="productDetailDialogVisible" width="700px">
      <div v-if="productDetail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="产品名称">{{ productDetail.name }}</el-descriptions-item>
          <el-descriptions-item label="产品编号">{{ productDetail.code }}</el-descriptions-item>
          <el-descriptions-item label="首字母">{{ productDetail.pinyin }}</el-descriptions-item>
          <el-descriptions-item label="分类">{{ productDetail.categoryName }}</el-descriptions-item>
          <el-descriptions-item label="单位">{{ productDetail.unitName }}</el-descriptions-item>
          <el-descriptions-item label="规格">{{ productDetail.spec }}</el-descriptions-item>
          <el-descriptions-item label="含税价格">¥{{ productDetail.taxPrice }}</el-descriptions-item>
          <el-descriptions-item label="税点">{{ productDetail.taxRate }}%</el-descriptions-item>
          <el-descriptions-item label="工时">{{ productDetail.workHours }} 小时</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="productDetail.status === 1 ? 'success' : 'info'">
              {{ productDetail.status === 1 ? '有效' : '已删除' }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>

        <div v-if="productDetail.customAttrs && productDetail.customAttrs.length > 0" style="margin-top: 20px;">
          <h4 style="margin-bottom: 15px; color: #606266;">自定义属性</h4>
          <el-descriptions :column="2" border>
            <el-descriptions-item
              v-for="attr in productDetail.customAttrs"
              :key="attr.attrId"
              :label="attr.attrName"
            >
              {{ attr.attrValue }}
            </el-descriptions-item>
          </el-descriptions>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { getOrderList, getOrderDetail, createOrder, updateOrder, abandonOrder } from '@/api/order'
import { getProductList, getProductDetail } from '@/api/product'
import Pagination from '@/components/Pagination'

export default {
  name: 'OrderList',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 20,
        orderNo: '',
        keyword: '',
        startTime: '',
        endTime: '',
        status: 1
      },
      dateRange: [],
      detailDialogVisible: false,
      orderDetail: null,
      productDetailDialogVisible: false,
      productDetail: null,
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑报价单',
        create: '新增报价单'
      },
      temp: {
        id: undefined,
        orderNo: '',
        createdAt: '',
        remark: '',
        items: []
      },
      rules: {},
      productOptions: [],
      productSearchLoading: false
    }
  },
  computed: {
    currentUserName() {
      const userInfo = this.$store.state.user.userInfo
      return userInfo ? userInfo.realName || userInfo.username : '当前用户'
    },
    currentDateTime() {
      const now = new Date()
      const year = now.getFullYear()
      const month = String(now.getMonth() + 1).padStart(2, '0')
      const day = String(now.getDate()).padStart(2, '0')
      const hours = String(now.getHours()).padStart(2, '0')
      const minutes = String(now.getMinutes()).padStart(2, '0')
      const seconds = String(now.getSeconds()).padStart(2, '0')
      return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
    },
    totalWorkHours() {
      if (!this.temp.items || this.temp.items.length === 0) {
        return 0
      }
      const total = this.temp.items.reduce((sum, item) => {
        const workHours = parseFloat(item.workHours) || 0
        const quantity = parseFloat(item.quantity) || 0
        return sum + (workHours * quantity)
      }, 0)
      return total.toFixed(2)
    }
  },
  created() {
    this.getList()
    this.getProductOptions()
  },
  methods: {
    getList() {
      this.listLoading = true
      if (this.dateRange && this.dateRange.length === 2) {
        this.listQuery.startTime = this.dateRange[0]
        this.listQuery.endTime = this.dateRange[1]
      }
      getOrderList(this.listQuery).then(response => {
        this.list = response.list
        this.total = response.total
        this.listLoading = false
      })
    },
    getProductOptions(keyword = '') {
      this.productSearchLoading = true
      getProductList({ page: 1, size: 100, keyword: keyword }).then(response => {
        this.productOptions = response.list
        this.productSearchLoading = false
      }).catch(() => {
        this.productSearchLoading = false
      })
    },
    remoteSearchProduct(query) {
      if (query !== '') {
        this.getProductOptions(query)
      } else {
        this.getProductOptions()
      }
    },
    handleFilter() {
      this.listQuery.page = 1
      this.getList()
    },
    resetTemp() {
      this.temp = {
        id: undefined,
        orderNo: '',
        createdAt: '',
        remark: '',
        items: []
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
    handleUpdate(row) {
      getOrderDetail({ id: row.id }).then(response => {
        this.temp = {
          id: response.id,
          orderNo: response.orderNo,
          createdAt: response.createdAt,
          remark: response.remark,
          items: response.items.map(item => ({
            productId: item.productId,
            productName: item.productName,
            productCode: item.productCode,
            spec: item.spec,
            quantity: item.quantity,
            unitPrice: item.unitPrice,
            workHours: item.workHours || 0
          }))
        }
        this.dialogStatus = 'update'
        this.dialogFormVisible = true
        this.$nextTick(() => {
          this.$refs['dataForm'].clearValidate()
        })
      })
    },
    handleAddItem() {
      this.temp.items.push({
        productId: undefined,
        productName: '',
        productCode: '',
        spec: '',
        quantity: 1,
        unitPrice: 0,
        workHours: 0
      })
    },
    handleRemoveItem(index) {
      this.temp.items.splice(index, 1)
    },
    handleProductChange(index) {
      const productId = this.temp.items[index].productId
      const product = this.productOptions.find(p => p.id === productId)
      if (product) {
        this.temp.items[index].productName = product.name
        this.temp.items[index].productCode = product.code
        this.temp.items[index].spec = product.spec
        this.temp.items[index].unitPrice = product.taxPrice || 0
        this.temp.items[index].workHours = product.workHours || 0
      }
    },
    calculateWorkHours() {
      // 触发totalWorkHours的重新计算
      this.$forceUpdate()
    },
    handleQuantityBlur(row) {
      // 失去焦点时验证：确保数量是整数且不小于1
      if (!row.quantity || row.quantity < 1) {
        row.quantity = 1
      } else {
        row.quantity = Math.floor(row.quantity)
      }
      this.calculateWorkHours()
    },
    validateOrderItems() {
      // 检查是否有空产品
      const emptyItems = this.temp.items.filter(item => !item.productId || !item.productName)
      if (emptyItems.length > 0) {
        this.$message.error('请选择所有产品，不能有空的产品行')
        return false
      }

      // 检查产品ID是否重复
      const productIds = this.temp.items.map(item => item.productId)
      const uniqueIds = new Set(productIds)
      if (productIds.length !== uniqueIds.size) {
        this.$message.error('报价单明细中存在重复的产品，请检查')
        return false
      }

      return true
    },
    createData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          if (this.temp.items.length === 0) {
            this.$message.error('请至少添加一个产品')
            return
          }

          // 验证报价单明细
          if (!this.validateOrderItems()) {
            return
          }

          createOrder(this.temp).then(() => {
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
    updateData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          if (this.temp.items.length === 0) {
            this.$message.error('请至少添加一个产品')
            return
          }

          // 验证报价单明细
          if (!this.validateOrderItems()) {
            return
          }

          updateOrder(this.temp).then(() => {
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
    handleDetail(row) {
      getOrderDetail({ id: row.id }).then(response => {
        this.orderDetail = response
        this.detailDialogVisible = true
      })
    },
    handleProductDetail(productId) {
      getProductDetail({ id: productId }).then(response => {
        this.productDetail = response
        this.productDetailDialogVisible = true
      }).catch(error => {
        this.$message.error('获取产品详情失败')
        console.error(error)
      })
    },
    handleAbandon(row) {
      this.$confirm('确定要废弃该报价单吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        abandonOrder({ id: row.id }).then(() => {
          this.$message({
            message: '报价单已废弃',
            type: 'success'
          })
          this.getList()
        })
      })
    },
    handleExport(row) {
      // 使用window.open直接下载文件
      const baseURL = process.env.VUE_APP_BASE_API || '/api/v1'
      const token = this.$store.getters.token
      const url = `${baseURL}/order/export?id=${row.id}`

      // 创建一个隐藏的a标签来触发下载
      const link = document.createElement('a')
      link.href = url
      link.setAttribute('download', `报价单明细_${row.orderNo}.xlsx`)

      // 需要在请求中添加token
      fetch(url, {
        method: 'GET',
        headers: {
          'Admin-Token': token
        }
      })
        .then(response => response.blob())
        .then(blob => {
          const url = window.URL.createObjectURL(blob)
          const a = document.createElement('a')
          a.href = url
          a.download = `报价单明细_${row.orderNo}.xlsx`
          document.body.appendChild(a)
          a.click()
          window.URL.revokeObjectURL(url)
          document.body.removeChild(a)
        })
        .catch(error => {
          console.error('导出失败:', error)
          this.$message.error('导出失败')
        })
    }
  }
}
</script>

<style scoped>
.link-type {
  color: #409EFF;
  cursor: pointer;
}
.link-type:hover {
  text-decoration: underline;
}

/* 日期范围选择器分隔符样式调整 */
.filter-container >>> .el-date-editor .el-range-separator {
  padding: 0 10px;
  width: auto;
}

/* 隐藏数字输入框的上下箭头 */
.el-input >>> input[type="number"]::-webkit-outer-spin-button,
.el-input >>> input[type="number"]::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.el-input >>> input[type="number"] {
  -moz-appearance: textfield;
}
</style>
