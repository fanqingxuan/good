<template>
  <el-dialog
    title="安防监控计算器"
    :visible.sync="dialogVisible"
    width="900px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-row :gutter="20">
      <!-- 左侧：参数设置 -->
      <el-col :span="12">
        <el-form label-width="100px" size="small">
          <el-form-item label="摄像头数量">
            <el-input-number v-model="form.cameraCount" :min="1" :max="10000" />
            <span class="unit">台</span>
          </el-form-item>

          <el-form-item label="录像分辨率">
            <el-select v-model="form.resolutionId" style="width: 100%">
              <el-option label="720P (1280×720) - 基准码率: 2.0 Mbps" :value="1" />
              <el-option label="1080P (1920×1080) - 基准码率: 4.0 Mbps" :value="2" />
              <el-option label="2K (2560×1440) - 基准码率: 6.0 Mbps" :value="3" />
              <el-option label="4K (3840×2160) - 基准码率: 12.0 Mbps" :value="4" />
              <el-option label="8MP (3840×2160) - 基准码率: 16.0 Mbps" :value="5" />
              <el-option label="12MP (4000×3000) - 基准码率: 20.0 Mbps" :value="6" />
            </el-select>
          </el-form-item>

          <el-form-item label="录像帧率">
            <el-slider v-model="form.fps" :min="1" :max="60" show-input />
          </el-form-item>

          <el-form-item label="保存天数">
            <el-input-number v-model="form.days" :min="1" :max="9999" />
            <span class="unit">天</span>
          </el-form-item>

          <el-form-item label="编码格式">
            <el-select v-model="form.codecId" style="width: 100%">
              <el-option label="H.264 (标准压缩)" :value="1" />
              <el-option label="H.265 (高效压缩)" :value="2" />
              <el-option label="H.265+ (智能压缩)" :value="3" />
              <el-option label="AV1 (最新压缩)" :value="4" />
            </el-select>
          </el-form-item>

          <el-form-item label="录像模式">
            <el-checkbox v-model="form.isContinuousRecording">24小时不间断</el-checkbox>
            <el-checkbox v-model="form.isMotionRecording" :disabled="form.isContinuousRecording">移动侦测</el-checkbox>
            <el-checkbox v-model="form.isAudioRecording">录制音频</el-checkbox>
          </el-form-item>
        </el-form>

        <!-- 计算结果 -->
        <el-divider content-position="left">计算结果</el-divider>
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="存储需求">{{ storageDisplay }}</el-descriptions-item>
          <el-descriptions-item label="带宽需求">{{ bandwidthDisplay }}</el-descriptions-item>
          <el-descriptions-item label="硬盘需求">{{ hddDisplay }}</el-descriptions-item>
        </el-descriptions>
      </el-col>

      <!-- 右侧：设备清单 -->
      <el-col :span="12">
        <el-divider content-position="left">设备清单预览</el-divider>
        <el-table :data="deviceList" size="small" max-height="400">
          <el-table-column prop="name" label="设备" width="120" />
          <el-table-column prop="spec" label="规格" width="80" />
          <el-table-column prop="quantity" label="数量" width="70" />
          <el-table-column label="产品" min-width="150">
            <template slot-scope="scope">
              <el-select
                v-model="scope.row.selectedProductId"
                size="mini"
                placeholder="选择产品"
                style="width: 100%"
                :disabled="!scope.row.products || scope.row.products.length === 0"
              >
                <el-option
                  v-for="p in scope.row.products"
                  :key="p.productId"
                  :label="`${p.productName} (¥${p.taxPrice})`"
                  :value="p.productId"
                />
              </el-select>
              <div v-if="!scope.row.products || scope.row.products.length === 0" class="no-product">
                未配置产品
              </div>
            </template>
          </el-table-column>
        </el-table>

        <div class="total-section">
          <span>预估总价：</span>
          <span class="total-price">¥ {{ totalPrice.toFixed(2) }}</span>
        </div>
      </el-col>
    </el-row>

    <div slot="footer">
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="creating" @click="handleCreateOrder">生成报价单</el-button>
    </div>
  </el-dialog>
</template>

<script>
import { getDeviceTypeList } from '@/api/calculator'
import { createOrder } from '@/api/order'
import { buildDeviceList, formatStorage, formatBandwidth } from './calculator'

export default {
  name: 'SecurityCalculator',
  props: {
    visible: {
      type: Boolean,
      default: false
    }
  },
  data() {
    return {
      dialogVisible: false,
      creating: false,
      form: {
        cameraCount: 8,
        resolutionId: 2,
        fps: 30,
        days: 30,
        codecId: 2,
        isMotionRecording: false,
        isContinuousRecording: true,
        isAudioRecording: false
      },
      deviceTypes: [],
      deviceList: []
    }
  },
  computed: {
    calculationResult() {
      return buildDeviceList(this.form)
    },
    storageDisplay() {
      const info = formatStorage(this.calculationResult.storage.totalStorageGB)
      return `${info.display} ${info.unit}`
    },
    bandwidthDisplay() {
      const info = formatBandwidth(this.calculationResult.storage.totalBandwidth)
      return `${info.display} ${info.unit}`
    },
    hddDisplay() {
      const { hddPlan } = this.calculationResult
      return `${hddPlan.count} 块 (${hddPlan.sizeTB}TB/块)`
    },
    totalPrice() {
      return this.deviceList.reduce((sum, item) => {
        if (item.selectedProductId && item.products) {
          const product = item.products.find(p => p.productId === item.selectedProductId)
          if (product) {
            return sum + (product.taxPrice || 0) * item.quantity
          }
        }
        return sum
      }, 0)
    }
  },
  watch: {
    visible(val) {
      this.dialogVisible = val
      if (val) {
        this.loadDeviceTypes()
      }
    },
    form: {
      handler() {
        this.updateDeviceList()
      },
      deep: true
    }
  },
  methods: {
    async loadDeviceTypes() {
      try {
        const res = await getDeviceTypeList()
        this.deviceTypes = res.list || []
        this.updateDeviceList()
      } catch (e) {
        console.error('加载设备类型失败', e)
      }
    },
    updateDeviceList() {
      const { devices } = this.calculationResult
      this.deviceList = devices.map(device => {
        // 查找匹配的设备类型
        const matchedType = this.deviceTypes.find(dt =>
          dt.typeCode === device.typeCode &&
          (device.specCode === null || dt.specCode === device.specCode)
        )
        const products = matchedType ? matchedType.products : []
        const defaultProduct = products.find(p => p.isDefault === 1) || products[0]

        return {
          ...device,
          products,
          selectedProductId: defaultProduct ? defaultProduct.productId : null
        }
      })
    },
    async handleCreateOrder() {
      // 检查是否所有设备都选择了产品
      const missingProducts = this.deviceList.filter(d => !d.selectedProductId && d.products && d.products.length > 0)
      if (missingProducts.length > 0) {
        this.$message.warning('请为所有设备选择产品')
        return
      }

      // 过滤掉没有产品的设备
      const items = this.deviceList
        .filter(d => d.selectedProductId)
        .map(d => ({
          productId: d.selectedProductId,
          quantity: d.quantity
        }))

      if (items.length === 0) {
        this.$message.warning('没有可添加的产品，请先配置设备产品映射')
        return
      }

      this.creating = true
      try {
        const res = await createOrder({
          projectName: '监控系统预算',
          items
        })
        this.$message.success('报价单创建成功')
        this.$emit('created', res.data)
        this.handleClose()
      } catch (e) {
        this.$message.error('创建失败: ' + (e.message || '未知错误'))
      } finally {
        this.creating = false
      }
    },
    handleClose() {
      this.$emit('update:visible', false)
    }
  }
}
</script>

<style scoped>
.unit {
  margin-left: 8px;
  color: #909399;
}
.no-product {
  color: #f56c6c;
  font-size: 12px;
}
.total-section {
  margin-top: 16px;
  text-align: right;
  font-size: 14px;
}
.total-price {
  font-size: 20px;
  font-weight: bold;
  color: #f56c6c;
}
</style>
