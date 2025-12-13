<template>
  <div class="app-container">
    <div class="filter-container">
      <el-date-picker
        v-model="dateRange"
        type="daterange"
        range-separator="-"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        class="filter-item"
        style="width: 280px"
        value-format="yyyy-MM-dd"
      />
      <el-select
        v-model="listQuery.status"
        placeholder="状态"
        clearable
        style="width: 100px"
        class="filter-item"
      >
        <el-option label="全部" :value="-1" />
        <el-option label="待审批" :value="1" />
        <el-option label="已审批" :value="2" />
        <el-option label="已废弃" :value="0" />
      </el-select>
      <el-input
        v-model="listQuery.orderNo"
        placeholder="报价单号"
        style="width: 130px;"
        class="filter-item"
      />
      <el-input
        v-model="listQuery.keyword"
        placeholder="工程名称"
        style="width: 130px;"
        class="filter-item"
      />
      <el-button class="filter-item" type="primary" icon="el-icon-search" @click="handleFilter">搜索</el-button>
      <el-button class="filter-item" type="primary" icon="el-icon-plus" @click="handleCreate">新增</el-button>
      <el-button class="filter-item" type="success" icon="el-icon-cpu" @click="showCalculator = true">计算器</el-button>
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
      <el-table-column label="工程名称" min-width="200px">
        <template slot-scope="{row}">
          <span>{{ row.projectName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="工程编号" width="120px">
        <template slot-scope="{row}">
          <span>{{ row.projectCode || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="备注" min-width="120px">
        <template slot-scope="{row}">
          <span>{{ row.remark }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100px" align="center">
        <template slot-scope="{row}">
          <el-tag v-if="row.status === 0" type="info">已废弃</el-tag>
          <el-tag v-else-if="row.status === 1" type="warning">待审批</el-tag>
          <el-tag v-else-if="row.status === 2" type="success">已审批</el-tag>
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
      <el-table-column label="创建人" width="100px">
        <template slot-scope="{row}">
          <span>{{ row.createdByName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="180px" align="center">
        <template slot-scope="{row}">
          <span>{{ row.createdAt }}</span>
        </template>
      </el-table-column>
      <el-table-column label="审批人" width="100px">
        <template slot-scope="{row}">
          <span>{{ row.approvedByName || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="审批时间" width="180px" align="center">
        <template slot-scope="{row}">
          <span>{{ row.approvedAt || '-' }}</span>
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
      <el-table-column label="操作" align="center" width="400" class-name="small-padding fixed-width">
        <template slot-scope="{row}">
          <el-button v-if="row.status === 1" type="primary" size="mini" @click="handleUpdate(row)">
            编辑
          </el-button>
          <el-button v-if="row.status === 1" size="mini" type="danger" @click="handleAbandon(row)">
            废弃
          </el-button>
          <el-button v-if="row.status === 1 && currentUserType === 1" size="mini" type="success" @click="handleApprove(row)">
            审批
          </el-button>
          <el-button v-if="currentUserType !== 3" size="mini" type="success" @click="handleExport(row)">
            导出Excel
          </el-button>
          <el-button size="mini" type="warning" @click="handleExportPdf(row)">
            导出PDF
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

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="工程名称" prop="projectName">
              <el-input v-model="temp.projectName" placeholder="请输入工程名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工程编号">
              <el-input v-model="temp.projectCode" placeholder="请输入工程编号" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注">
          <el-input v-model="temp.remark" type="textarea" :rows="2" placeholder="请输入备注" />
        </el-form-item>
        <el-form-item label="报价单明细">
          <el-button type="primary" size="small" icon="el-icon-plus" @click="handleShowProductDialog">添加产品</el-button>
          <div style="max-height: 400px; overflow-y: auto; margin-top: 10px;">
            <el-table :data="temp.items" border style="width: 100%;">
              <el-table-column label="产品名称" width="200" fixed="left">
                <template slot-scope="{row}">
                  {{ row.productName }}
                </template>
              </el-table-column>
              <el-table-column label="产品编号" width="120">
                <template slot-scope="{row}">
                  {{ row.productCode }}
                </template>
              </el-table-column>
              <el-table-column label="规格型号" width="120">
                <template slot-scope="{row}">
                  {{ row.spec }}
                </template>
              </el-table-column>

              <!-- 动态自定义属性列 -->
              <el-table-column
                v-for="attr in customAttrsForSelect"
                :key="attr.id"
                :label="attr.attrName"
                :min-width="120"
              >
                <template slot-scope="{row}">
                  {{ getCustomAttrValue(row, attr.id) }}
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
              <el-table-column label="安装单价" width="100">
                <template slot-scope="{row}">
                  ¥{{ row.installPrice || 0 }}
                </template>
              </el-table-column>
              <el-table-column label="安装费用" width="100">
                <template slot-scope="{row}">
                  ¥{{ ((row.installPrice || 0) * (row.quantity || 0)).toFixed(2) }}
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

    <!-- 选择产品对话框 -->
    <el-dialog title="选择产品" :visible.sync="productSelectDialogVisible" width="1200px">
      <div style="margin-bottom: 15px;">
        <el-input
          v-model="productSearchKeyword"
          placeholder="搜索产品名称/首字母/编号"
          style="width: 300px; margin-right: 10px;"
          clearable
          @keyup.enter.native="searchProducts"
        />
        <el-button type="primary" icon="el-icon-search" @click="searchProducts">搜索</el-button>
      </div>

      <el-table
        ref="productSelectTable"
        :data="productListForSelect"
        border
        style="width: 100%"
        max-height="450"
        @selection-change="handleProductSelectionChange"
      >
        <el-table-column type="selection" width="55" fixed="left" />
        <el-table-column prop="name" label="产品名称" min-width="150" fixed="left" />
        <el-table-column prop="code" label="产品编号" width="120" />
        <el-table-column prop="spec" label="规格型号" width="120" />
        <!-- 动态自定义属性列 -->
        <el-table-column
          v-for="attr in customAttrsForSelect"
          :key="attr.id"
          :label="attr.attrName"
          :min-width="120"
        >
          <template slot-scope="{row}">
            {{ getCustomAttrValue(row, attr.id) }}
          </template>
        </el-table-column>
        <el-table-column prop="unitName" label="单位" width="80" />
        <el-table-column prop="taxPrice" label="含税价格" width="100">
          <template slot-scope="{row}">
            ¥{{ row.taxPrice }}
          </template>
        </el-table-column>
        <el-table-column prop="installPrice" label="安装单价" width="100">
          <template slot-scope="{row}">
            ¥{{ row.installPrice || 0 }}
          </template>
        </el-table-column>
        <el-table-column prop="workHours" label="工时(h)" width="80" />
      </el-table>

      <pagination
        v-show="productSelectTotal > 0"
        :total="productSelectTotal"
        :page.sync="productSelectQuery.page"
        :limit.sync="productSelectQuery.size"
        @pagination="getProductListForSelect"
        style="margin-top: 10px;"
      />

      <div slot="footer" class="dialog-footer">
        <el-button @click="productSelectDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmAddProducts">确定添加</el-button>
      </div>
    </el-dialog>

    <!-- 报价单详情对话框 -->
    <el-dialog title="报价单详情" :visible.sync="detailDialogVisible" width="1000px">
      <div v-if="orderDetail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="报价单号">{{ orderDetail.orderNo }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag v-if="orderDetail.status === 0" type="info">已废弃</el-tag>
            <el-tag v-else-if="orderDetail.status === 1" type="warning">待审批</el-tag>
            <el-tag v-else-if="orderDetail.status === 2" type="success">已审批</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="工程名称">{{ orderDetail.projectName }}</el-descriptions-item>
          <el-descriptions-item label="工程编号">{{ orderDetail.projectCode || '-' }}</el-descriptions-item>
          <el-descriptions-item label="创建人">{{ orderDetail.createdByName }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ orderDetail.createdAt }}</el-descriptions-item>
          <el-descriptions-item label="总工时">{{ orderDetail.totalWorkHours || 0 }} 小时</el-descriptions-item>
          <el-descriptions-item label="备注">{{ orderDetail.remark }}</el-descriptions-item>
        </el-descriptions>

        <h4 style="margin-top: 20px;">报价单明细</h4>
        <el-table :data="orderDetail.items" border style="width: 100%; margin-top: 10px">
          <el-table-column prop="productName" label="产品名称" width="150" fixed="left">
            <template slot-scope="{row}">
              <span class="link-type" @click="viewProductDetailInOrder(row.productId)">{{ row.productName }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="productCode" label="产品编号" width="120" />
          <el-table-column prop="spec" label="规格型号" width="120" />

          <!-- 动态自定义属性列 -->
          <el-table-column
            v-for="attr in customAttrsForDetail"
            :key="attr.id"
            :label="attr.attrName"
            :min-width="120"
          >
            <template slot-scope="{row}">
              {{ getCustomAttrValue(row, attr.id) }}
            </template>
          </el-table-column>

          <el-table-column prop="quantity" label="数量" width="80" />
          <el-table-column prop="unitPrice" label="单价" width="100">
            <template slot-scope="{row}">
              ¥{{ row.unitPrice }}
            </template>
          </el-table-column>
          <el-table-column prop="installPrice" label="安装单价" width="100">
            <template slot-scope="{row}">
              ¥{{ row.installPrice || 0 }}
            </template>
          </el-table-column>
          <el-table-column label="安装费用" width="100">
            <template slot-scope="{row}">
              ¥{{ ((row.installPrice || 0) * (row.quantity || 0)).toFixed(2) }}
            </template>
          </el-table-column>
          <el-table-column prop="workHoursTotal" label="工时合计" width="100" />
        </el-table>
      </div>
    </el-dialog>

    <!-- 产品详情（含自定义属性）对话框 -->
    <el-dialog title="产品详情" :visible.sync="productDetailDialogVisible" width="700px">
      <div v-if="productDetail" v-loading="productDetailLoading">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="产品名称">{{ productDetail.name }}</el-descriptions-item>
          <el-descriptions-item label="产品编号">{{ productDetail.code }}</el-descriptions-item>
          <el-descriptions-item label="首字母">{{ productDetail.pinyin }}</el-descriptions-item>
          <el-descriptions-item label="单位">{{ productDetail.unitName }}</el-descriptions-item>
          <el-descriptions-item label="规格型号">{{ productDetail.spec }}</el-descriptions-item>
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
        <div v-else style="margin-top: 20px;">
          <el-empty description="暂无自定义属性" :image-size="80"></el-empty>
        </div>
      </div>
    </el-dialog>

    <!-- 安防监控计算器 -->
    <security-calculator :visible.sync="showCalculator" @created="handleCalculatorCreated" />
  </div>
</template>

<script>
import { getOrderList, getOrderDetail, createOrder, updateOrder, abandonOrder, approveOrder } from '@/api/order'
import { getProductList, getProductDetail } from '@/api/product'
import { getCustomAttrList } from '@/api/custom-attr'
import Pagination from '@/components/Pagination'
import SecurityCalculator from '@/components/SecurityCalculator'

export default {
  name: 'OrderList',
  components: { Pagination, SecurityCalculator },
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
        status: -1
      },
      dateRange: [],
      detailDialogVisible: false,
      orderDetail: null,
      productDetailDialogVisible: false,
      productDetail: null,
      productDetailLoading: false,
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑报价单',
        create: '新增报价单'
      },
      temp: {
        id: undefined,
        orderNo: '',
        projectName: '',
        projectCode: '',
        createdAt: '',
        remark: '',
        items: []
      },
      rules: {
        projectName: [{ required: true, message: '工程名称必填', trigger: 'blur' }]
      },
      productOptions: [],
      productSearchLoading: false,
      productSelectDialogVisible: false,
      productSearchKeyword: '',
      productListForSelect: [],
      productSelectTotal: 0,
      productSelectQuery: {
        page: 1,
        size: 10,
        keyword: '',
        forSelection: 1 // 用于报价单选择产品场景，显示所有产品
      },
      selectedProducts: [],
      customAttrsForSelect: [],
      customAttrsForDetail: [],
      showCalculator: false
    }
  },
  computed: {
    currentUserName() {
      const userInfo = this.$store.state.user.userInfo
      return userInfo ? userInfo.realName || userInfo.username : '当前用户'
    },
    currentUserType() {
      const userInfo = this.$store.state.user.userInfo
      return userInfo ? userInfo.userType : null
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
      getProductList({ page: 1, size: 100, keyword: keyword, forSelection: 1 }).then(response => {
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
        projectName: '',
        projectCode: '',
        createdAt: '',
        remark: '',
        items: []
      }
    },
    handleCreate() {
      this.resetTemp()
      this.dialogStatus = 'create'
      this.dialogFormVisible = true
      this.loadCustomAttrsForSelect() // 加载自定义属性
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    handleUpdate(row) {
      getOrderDetail({ id: row.id }).then(async response => {
        // 加载自定义属性定义
        this.loadCustomAttrsForSelect()

        // 为每个产品加载自定义属性值
        const itemsWithAttrs = await Promise.all(
          response.items.map(async (item) => {
            try {
              const detailResponse = await getProductDetail({ id: item.productId })
              return {
                productId: item.productId,
                productName: item.productName,
                productCode: item.productCode,
                spec: item.spec,
                quantity: item.quantity,
                unitPrice: item.unitPrice,
                installPrice: item.installPrice || 0,
                workHours: item.workHours || 0,
                customAttrs: detailResponse.customAttrs || []
              }
            } catch (error) {
              console.error(`加载产品 ${item.productId} 详情失败:`, error)
              return {
                productId: item.productId,
                productName: item.productName,
                productCode: item.productCode,
                spec: item.spec,
                quantity: item.quantity,
                unitPrice: item.unitPrice,
                installPrice: item.installPrice || 0,
                workHours: item.workHours || 0,
                customAttrs: []
              }
            }
          })
        )

        this.temp = {
          id: response.id,
          orderNo: response.orderNo,
          projectName: response.projectName,
          projectCode: response.projectCode,
          createdAt: response.createdAt,
          remark: response.remark,
          items: itemsWithAttrs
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
        installPrice: 0,
        workHours: 0
      })
    },
    handleShowProductDialog() {
      this.productSelectDialogVisible = true
      this.productSearchKeyword = ''
      this.productSelectQuery.keyword = ''
      this.productSelectQuery.page = 1
      this.selectedProducts = []
      this.loadCustomAttrsForSelect()
      this.getProductListForSelect()
    },
    async loadCustomAttrsForSelect() {
      // 加载所有自定义属性用于表头
      try {
        const response = await getCustomAttrList({ page: 1, size: 100 })
        this.customAttrsForSelect = response.list || []
        console.log('自定义属性列表:', this.customAttrsForSelect)
      } catch (error) {
        console.error('加载自定义属性失败:', error)
      }
    },
    async getProductListForSelect() {
      try {
        const response = await getProductList(this.productSelectQuery)
        const products = response.list || []

        // 获取已经在明细中的产品ID列表
        const existingProductIds = this.temp.items.map(item => item.productId)

        // 过滤掉已存在的产品
        const availableProducts = products.filter(product => !existingProductIds.includes(product.id))

        // 为每个产品加载自定义属性值
        const productsWithAttrs = await Promise.all(
          availableProducts.map(async (product) => {
            try {
              const detailResponse = await getProductDetail({ id: product.id })
              console.log(`产品 ${product.name} 的自定义属性:`, detailResponse.customAttrs)
              return {
                ...product,
                customAttrs: detailResponse.customAttrs || []
              }
            } catch (error) {
              console.error(`加载产品 ${product.id} 详情失败:`, error)
              return {
                ...product,
                customAttrs: []
              }
            }
          })
        )

        this.productListForSelect = productsWithAttrs
        this.productSelectTotal = response.total || 0
        console.log('产品列表（含自定义属性，已过滤）:', this.productListForSelect)
      } catch (error) {
        console.error('加载产品列表失败:', error)
      }
    },
    getCustomAttrValue(product, attrId) {
      if (!product.customAttrs || product.customAttrs.length === 0) {
        return '-'
      }
      const attr = product.customAttrs.find(a => a.attrId === attrId)
      return attr ? attr.attrValue : '-'
    },
    searchProducts() {
      this.productSelectQuery.keyword = this.productSearchKeyword
      this.productSelectQuery.page = 1
      this.getProductListForSelect()
    },
    handleProductSelectionChange(selection) {
      this.selectedProducts = selection
    },
    confirmAddProducts() {
      if (this.selectedProducts.length === 0) {
        this.$message.warning('请至少选择一个产品')
        return
      }

      console.log('选中的产品:', this.selectedProducts)

      // 追加选中的产品到报价单明细
      this.selectedProducts.forEach(product => {
        const newItem = {
          productId: product.id,
          productName: product.name,
          productCode: product.code,
          spec: product.spec,
          quantity: 1,
          unitPrice: product.taxPrice || 0,
          installPrice: product.installPrice || 0,
          workHours: product.workHours || 0,
          customAttrs: product.customAttrs || [] // 添加自定义属性
        }
        console.log('追加产品到明细:', newItem)
        this.temp.items.push(newItem)
      })

      console.log('明细列表（追加后）:', this.temp.items)

      this.$message.success(`成功追加 ${this.selectedProducts.length} 个产品`)

      // 清空选择
      this.selectedProducts = []
      this.$refs.productSelectTable.clearSelection()

      // 关闭选择产品对话框
      this.productSelectDialogVisible = false

      this.calculateWorkHours()
    },
    handleRemoveItem(index) {
      this.temp.items.splice(index, 1)
      // 如果产品选择对话框是打开状态，刷新产品列表
      if (this.productSelectDialogVisible) {
        this.getProductListForSelect()
      }
    },
    handleProductChange(index) {
      const productId = this.temp.items[index].productId
      const product = this.productOptions.find(p => p.id === productId)
      if (product) {
        // 加载产品详情（包括自定义属性）
        getProductDetail({ id: productId }).then(response => {
          this.temp.items[index].productName = product.name
          this.temp.items[index].productCode = product.code
          this.temp.items[index].spec = product.spec
          this.temp.items[index].unitPrice = product.taxPrice || 0
          this.temp.items[index].installPrice = product.installPrice || 0
          this.temp.items[index].workHours = product.workHours || 0
          this.temp.items[index].customAttrs = response.customAttrs || []
          this.$forceUpdate()
        }).catch(error => {
          console.error('加载产品详情失败:', error)
          this.temp.items[index].productName = product.name
          this.temp.items[index].productCode = product.code
          this.temp.items[index].spec = product.spec
          this.temp.items[index].unitPrice = product.taxPrice || 0
          this.temp.items[index].installPrice = product.installPrice || 0
          this.temp.items[index].workHours = product.workHours || 0
          this.temp.items[index].customAttrs = []
        })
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
      getOrderDetail({ id: row.id }).then(async response => {
        this.orderDetail = response

        // Load custom attributes
        try {
          const attrResponse = await getCustomAttrList({ page: 1, size: 100 })
          this.customAttrsForDetail = attrResponse.list || []
          console.log('订单详情 - 自定义属性列表:', this.customAttrsForDetail)
        } catch (error) {
          console.error('加载自定义属性失败:', error)
          this.customAttrsForDetail = []
        }

        // Load custom attribute values for each product in the order
        if (this.orderDetail.items && this.orderDetail.items.length > 0) {
          try {
            const itemsWithAttrs = await Promise.all(
              this.orderDetail.items.map(async (item) => {
                try {
                  const detailResponse = await getProductDetail({ id: item.productId })
                  return {
                    ...item,
                    customAttrs: detailResponse.customAttrs || []
                  }
                } catch (error) {
                  console.error(`加载产品 ${item.productId} 详情失败:`, error)
                  return {
                    ...item,
                    customAttrs: []
                  }
                }
              })
            )
            this.orderDetail.items = itemsWithAttrs
            console.log('订单详情 - 产品明细（含自定义属性）:', this.orderDetail.items)
          } catch (error) {
            console.error('加载产品自定义属性失败:', error)
          }
        }

        this.detailDialogVisible = true
      })
    },
    viewProductDetailInOrder(productId) {
      this.productDetailLoading = true
      this.productDetailDialogVisible = true
      getProductDetail({ id: productId }).then(response => {
        this.productDetail = response
        this.productDetailLoading = false
      }).catch(error => {
        this.$message.error('获取产品详情失败')
        console.error(error)
        this.productDetailLoading = false
      })
    },
    handleProductDetail(productId) {
      this.productDetailLoading = true
      this.productDetailDialogVisible = true
      getProductDetail({ id: productId }).then(response => {
        this.productDetail = response
        this.productDetailLoading = false
      }).catch(error => {
        this.$message.error('获取产品详情失败')
        console.error(error)
        this.productDetailLoading = false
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
    handleApprove(row) {
      this.$confirm('确定要审批通过该报价单吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        approveOrder({ id: row.id }).then(() => {
          this.$message({
            message: '报价单审批成功',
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
    },
    handleExportPdf(row) {
      // 导出PDF
      const baseURL = process.env.VUE_APP_BASE_API || '/api/v1'
      const token = this.$store.getters.token
      const url = `${baseURL}/order/export-pdf?id=${row.id}`

      // 使用fetch下载PDF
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
          a.download = `报价单_${row.projectName}_${row.orderNo}.pdf`
          document.body.appendChild(a)
          a.click()
          window.URL.revokeObjectURL(url)
          document.body.removeChild(a)
        })
        .catch(error => {
          console.error('导出PDF失败:', error)
          this.$message.error('导出PDF失败')
        })
    },
    handleCalculatorCreated(order) {
      // 计算器创建报价单成功后刷新列表
      this.getList()
    }
  }
}
</script>

<style lang="scss" scoped>
@import "@/styles/mixins.scss";

.link-type {
  color: #409EFF;
  cursor: pointer;
}
.link-type:hover {
  text-decoration: underline;
}

/* 日期范围选择器分隔符样式调整 */
.filter-container ::v-deep .el-date-editor .el-range-separator {
  padding: 0 10px;
  width: auto;
}

/* 隐藏数字输入框的上下箭头 */
.el-input ::v-deep input[type="number"]::-webkit-outer-spin-button,
.el-input ::v-deep input[type="number"]::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.el-input ::v-deep input[type="number"] {
  -moz-appearance: textfield;
}

// 移动端过滤区适配 - 完全垂直布局
@include mobile {
  .filter-container {
    display: flex;
    flex-direction: column;

    .el-date-picker,
    .el-input,
    .el-select {
      width: 100% !important;
      margin-bottom: 10px;
      margin-right: 0 !important;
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
      margin-left: 0 !important;
    }
  }
}

// 移动端主表格适配 - 只显示核心列
@include mobile {
  .el-table {
    font-size: 11px;

    ::v-deep .el-table__header th,
    ::v-deep .el-table__body td {
      padding: 5px 2px;

      .cell {
        padding: 0 5px;
        line-height: 1.4;
      }
    }

    // 只保留核心列：报价单号、工程名称、状态、操作
    // 隐藏：ID、工程编号、备注、总工时、总金额、所有人员时间字段
    ::v-deep .el-table__header th:nth-child(1),  // ID
    ::v-deep .el-table__body td:nth-child(1),
    ::v-deep .el-table__header th:nth-child(4),  // 工程编号
    ::v-deep .el-table__body td:nth-child(4),
    ::v-deep .el-table__header th:nth-child(5),  // 备注
    ::v-deep .el-table__body td:nth-child(5),
    ::v-deep .el-table__header th:nth-child(7),  // 总工时
    ::v-deep .el-table__body td:nth-child(7),
    ::v-deep .el-table__header th:nth-child(8),  // 总金额
    ::v-deep .el-table__body td:nth-child(8),
    ::v-deep .el-table__header th:nth-child(9),  // 创建人
    ::v-deep .el-table__body td:nth-child(9),
    ::v-deep .el-table__header th:nth-child(10), // 创建时间
    ::v-deep .el-table__body td:nth-child(10),
    ::v-deep .el-table__header th:nth-child(11), // 审批人
    ::v-deep .el-table__body td:nth-child(11),
    ::v-deep .el-table__header th:nth-child(12), // 审批时间
    ::v-deep .el-table__body td:nth-child(12),
    ::v-deep .el-table__header th:nth-child(13), // 废弃人
    ::v-deep .el-table__body td:nth-child(13),
    ::v-deep .el-table__header th:nth-child(14), // 废弃时间
    ::v-deep .el-table__body td:nth-child(14) {
      display: none;
    }

    // 操作列按钮垂直堆叠
    ::v-deep .el-table__body td:nth-child(15) {
      .cell {
        display: flex;
        flex-direction: column;
        gap: 5px;
        padding: 5px;

        .el-button {
          width: 100%;
          margin-left: 0 !important;
          padding: 5px 10px;
          font-size: 12px;
        }
      }
    }
  }
}

// 平板适配 - 部分显示
@include tablet {
  .el-table {
    font-size: 12px;

    // 隐藏部分列
    ::v-deep .el-table__header th:nth-child(5),  // 备注
    ::v-deep .el-table__body td:nth-child(5),
    ::v-deep .el-table__header th:nth-child(7),  // 总工时
    ::v-deep .el-table__body td:nth-child(7),
    ::v-deep .el-table__header th:nth-child(11), // 审批人
    ::v-deep .el-table__body td:nth-child(11),
    ::v-deep .el-table__header th:nth-child(12), // 审批时间
    ::v-deep .el-table__body td:nth-child(12),
    ::v-deep .el-table__header th:nth-child(13), // 废弃人
    ::v-deep .el-table__body td:nth-child(13),
    ::v-deep .el-table__header th:nth-child(14)  // 废弃时间
    ::v-deep .el-table__body td:nth-child(14) {
      display: none;
    }
  }
}

// 移动端对话框适配 - 全屏显示
@include mobile {
  ::v-deep .el-dialog {
    width: 100% !important;
    margin: 0 !important;
    height: 100vh;
    max-height: 100vh;
    border-radius: 0;
    display: flex;
    flex-direction: column;

    .el-dialog__header {
      padding: 15px;
      border-bottom: 1px solid #eee;
    }

    .el-dialog__body {
      flex: 1;
      overflow-y: auto;
      padding: 15px 10px;
    }

    .el-dialog__footer {
      padding: 10px 15px;
      border-top: 1px solid #eee;
    }

    // 表单响应式
    .el-form {
      .el-row {
        margin-left: 0 !important;
        margin-right: 0 !important;

        .el-col {
          padding: 0 !important;
          width: 100% !important;
          max-width: 100% !important;
        }
      }

      .el-form-item {
        margin-bottom: 15px;

        .el-form-item__label {
          font-size: 13px;
          padding: 0;
          line-height: 1.5;
          width: 80px !important;
        }

        .el-form-item__content {
          margin-left: 80px !important;
        }
      }

      .el-input__inner,
      .el-textarea__inner {
        font-size: 14px;
      }
    }

    // 对话框内的明细表格 - 横向滚动
    .el-table {
      font-size: 11px;
      min-width: 100%;

      ::v-deep .el-table__header-wrapper,
      ::v-deep .el-table__body-wrapper {
        overflow-x: auto;
      }

      ::v-deep .el-table__header th,
      ::v-deep .el-table__body td {
        padding: 5px 2px;

        .cell {
          padding: 0 3px;
          font-size: 11px;
        }
      }

      ::v-deep .el-input__inner {
        padding: 5px 8px;
        font-size: 12px;
      }

      ::v-deep .el-button--mini {
        padding: 5px 8px;
        font-size: 11px;
      }
    }

    // 报价单详情对话框的 el-descriptions
    .el-descriptions {
      ::v-deep .el-descriptions__header {
        margin-bottom: 10px;
      }

      ::v-deep .el-descriptions-item__label {
        font-size: 12px;
        width: 80px !important;
        padding: 8px 5px !important;
      }

      ::v-deep .el-descriptions-item__content {
        font-size: 12px;
        padding: 8px 5px !important;
      }
    }
  }

  // ========== 选择产品对话框专属样式 ==========
  .el-dialog__wrapper {
    // 选择产品对话框内的搜索区域
    .el-dialog__body > div:first-child {
      display: flex;
      flex-direction: column;
      margin-bottom: 15px !important;

      .el-input {
        width: 100% !important;
        margin-right: 0 !important;
        margin-bottom: 10px;
      }

      .el-button {
        width: 100%;
        margin-left: 0 !important;
      }
    }

    // 选择产品表格优化
    .el-table {
      // 移动端确保固定列正常显示
      ::v-deep .el-table__fixed {
        position: relative !important; // 取消绝对定位
        left: auto !important;
        height: auto !important;
        box-shadow: none !important;
        z-index: auto !important;
      }

      ::v-deep .el-table__fixed-right {
        display: none !important;
      }

      ::v-deep .el-table__fixed-right-patch {
        display: none !important;
      }

      // 主表格容器
      ::v-deep .el-table__body-wrapper {
        overflow-x: auto;
        -webkit-overflow-scrolling: touch;
      }

      // 表头和单元格样式
      ::v-deep .el-table__header th,
      ::v-deep .el-table__body td {
        padding: 8px 5px;

        .cell {
          padding: 0 5px;
          font-size: 12px;
          line-height: 1.4;
        }
      }

      // 隐藏部分非关键列
      // 选择框是第1列，产品名称是第2列，产品编号是第3列，规格型号是第4列
      ::v-deep .el-table__body tr td:nth-child(4),  // 规格型号
      ::v-deep .el-table__header tr th:nth-child(4) {
        display: none;
      }

      // 隐藏单位列（在主表格中，计算好位置）
      ::v-deep .el-table__body tr td:nth-child(7),  // 单位（动态属性列数不定）
      ::v-deep .el-table__header tr th:nth-child(7) {
        display: none;
      }

      // 隐藏安装单价
      ::v-deep .el-table__body tr td:nth-child(9),
      ::v-deep .el-table__header tr th:nth-child(9) {
        display: none;
      }

      // 隐藏工时
      ::v-deep .el-table__body tr td:nth-child(10),
      ::v-deep .el-table__header tr th:nth-child(10) {
        display: none;
      }

      // 选择框列 - 确保可见
      ::v-deep .el-table__fixed {
        .el-table__header th,
        .el-table__body td {
          background: #fff !important;

          .el-checkbox {
            display: inline-block !important;
          }
        }

        // 选择框列宽度
        .el-table__header th:first-child,
        .el-table__body td:first-child {
          min-width: 45px !important;
        }

        // 产品名称列
        .el-table__header th:nth-child(2),
        .el-table__body td:nth-child(2) {
          min-width: 140px !important;
        }
      }

      // 价格列高亮
      ::v-deep .el-table__body tr td:nth-child(8) .cell {
        font-weight: 600;
        color: #f56c6c;
      }
    }

    // h4标题优化
    h4 {
      font-size: 14px;
      margin-top: 15px !important;
      margin-bottom: 10px !important;
    }
  }

  // ========== el-descriptions 单列布局 ==========
  ::v-deep .el-descriptions {
    .el-descriptions__body {
      .el-descriptions__table {
        display: block !important;

        tbody {
          display: block !important;

          tr {
            display: block !important;
            border-bottom: 1px solid #ebeef5;

            &:last-child {
              border-bottom: none;
            }

            .el-descriptions-item__cell {
              display: block !important;
              width: 100% !important;
              border: none !important;
            }

            .el-descriptions-item__label {
              display: block;
              width: 100% !important;
              background: #fafafa !important;
              border-bottom: 1px solid #ebeef5;
              font-weight: 600;
            }

            .el-descriptions-item__content {
              display: block;
              width: 100% !important;
            }
          }
        }
      }
    }
  }
}

// 移动端按钮组垂直排列
@include mobile {
  .dialog-footer {
    display: flex;
    flex-direction: column;
    padding: 10px 15px;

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

// 平板对话框适配
@include tablet {
  ::v-deep .el-dialog {
    width: 90% !important;

    .el-table {
      font-size: 12px;
    }
  }
}
</style>
