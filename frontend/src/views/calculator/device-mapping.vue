<template>
  <div class="app-container">
    <el-card>
      <div slot="header">
        <span>设备产品映射配置</span>
      </div>

      <el-table :data="deviceTypes" v-loading="loading" border style="width: 100%">
        <el-table-column prop="typeName" label="设备类型" width="150" />
        <el-table-column prop="specName" label="规格" width="100">
          <template slot-scope="{row}">
            {{ row.specName || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="关联产品" min-width="400">
          <template slot-scope="{row}">
            <div v-if="row.products && row.products.length > 0" class="product-info">
              <span class="product-name">{{ row.products[0].productName }}</span>
              <span class="product-price">(¥{{ row.products[0].taxPrice }})</span>
              <el-button type="text" size="mini" @click="handleChangeProduct(row)">更换</el-button>
              <el-button type="text" size="mini" style="color: #f56c6c;" @click="handleRemoveProduct(row)">移除</el-button>
            </div>
            <div v-else>
              <span class="no-product">未配置</span>
              <el-button type="text" icon="el-icon-plus" @click="handleAddProduct(row)">选择产品</el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 选择产品对话框 -->
    <el-dialog title="选择产品" :visible.sync="productDialogVisible" width="800px">
      <div style="margin-bottom: 15px;">
        <el-input
          v-model="productKeyword"
          placeholder="搜索产品名称/编号"
          style="width: 300px; margin-right: 10px;"
          clearable
          @keyup.enter.native="searchProducts"
        />
        <el-button type="primary" icon="el-icon-search" @click="searchProducts">搜索</el-button>
      </div>

      <el-table
        :data="productList"
        border
        style="width: 100%"
        max-height="400"
        @row-click="handleSelectProduct"
        highlight-current-row
      >
        <el-table-column prop="name" label="产品名称" min-width="150" />
        <el-table-column prop="code" label="产品编号" width="120" />
        <el-table-column prop="spec" label="规格型号" width="120" />
        <el-table-column prop="taxPrice" label="含税价格" width="100">
          <template slot-scope="{row}">
            ¥{{ row.taxPrice }}
          </template>
        </el-table-column>
        <el-table-column prop="unitName" label="单位" width="80" />
      </el-table>

      <pagination
        v-show="productTotal > 0"
        :total="productTotal"
        :page.sync="productQuery.page"
        :limit.sync="productQuery.size"
        @pagination="getProductList"
        style="margin-top: 10px;"
      />
    </el-dialog>
  </div>
</template>

<script>
import { getDeviceTypeList, addDeviceProduct, deleteDeviceProduct } from '@/api/calculator'
import { getProductList } from '@/api/product'
import Pagination from '@/components/Pagination'

export default {
  name: 'DeviceMapping',
  components: { Pagination },
  data() {
    return {
      loading: false,
      deviceTypes: [],
      productDialogVisible: false,
      currentDeviceType: null,
      productKeyword: '',
      productList: [],
      productTotal: 0,
      productQuery: {
        page: 1,
        size: 10,
        keyword: ''
      }
    }
  },
  created() {
    this.loadDeviceTypes()
  },
  methods: {
    async loadDeviceTypes() {
      this.loading = true
      try {
        const res = await getDeviceTypeList()
        this.deviceTypes = res.list || []
      } catch (e) {
        this.$message.error('加载设备类型失败')
      } finally {
        this.loading = false
      }
    },
    handleAddProduct(deviceType) {
      this.currentDeviceType = deviceType
      this.productKeyword = ''
      this.productQuery.keyword = ''
      this.productQuery.page = 1
      this.productDialogVisible = true
      this.getProductList()
    },
    handleChangeProduct(deviceType) {
      this.handleAddProduct(deviceType)
    },
    async getProductList() {
      try {
        this.productQuery.keyword = this.productKeyword
        const res = await getProductList(this.productQuery)
        this.productList = res.list || []
        this.productTotal = res.total || 0
      } catch (e) {
        console.error('加载产品列表失败', e)
      }
    },
    searchProducts() {
      this.productQuery.page = 1
      this.getProductList()
    },
    async handleSelectProduct(product) {
      if (!this.currentDeviceType) return

      try {
        // 如果已有产品，先删除
        if (this.currentDeviceType.products && this.currentDeviceType.products.length > 0) {
          await deleteDeviceProduct({ id: this.currentDeviceType.products[0].id })
        }
        // 添加新产品
        await addDeviceProduct({
          deviceTypeId: this.currentDeviceType.id,
          productId: product.id,
          isDefault: 1
        })
        this.$message.success('设置成功')
        this.productDialogVisible = false
        this.loadDeviceTypes()
      } catch (e) {
        this.$message.error(e.message || '操作失败')
      }
    },
    async handleRemoveProduct(deviceType) {
      if (!deviceType.products || deviceType.products.length === 0) return
      try {
        await this.$confirm('确定要移除该产品映射吗？', '提示', { type: 'warning' })
        await deleteDeviceProduct({ id: deviceType.products[0].id })
        this.$message.success('删除成功')
        this.loadDeviceTypes()
      } catch (e) {
        if (e !== 'cancel') {
          this.$message.error(e.message || '删除失败')
        }
      }
    }
  }
}
</script>

<style scoped>
.product-info {
  display: flex;
  align-items: center;
  gap: 8px;
}
.product-name {
  font-weight: 500;
}
.product-price {
  color: #f56c6c;
}
.no-product {
  color: #909399;
  margin-right: 8px;
}
</style>
