<template>
  <div class="app-container">
    <div class="filter-container">
      <el-select
        v-model="listQuery.categoryId"
        placeholder="选择分类"
        style="width: 200px;"
        class="filter-item"
        @change="handleFilter"
      >
        <el-option label="全部分类" :value="undefined" />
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
        新增属性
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
      <el-table-column label="所属分类" min-width="120px">
        <template slot-scope="{row}">
          <span>{{ row.categoryName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="属性名称" min-width="150px">
        <template slot-scope="{row}">
          <span>{{ row.attrName }}</span>
        </template>
      </el-table-column>
      <el-table-column label="属性类型" width="120px" align="center">
        <template slot-scope="{row}">
          <el-tag>{{ attrTypeMap[row.attrType] || row.attrType }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="是否必填" width="100px" align="center">
        <template slot-scope="{row}">
          <el-tag :type="row.isRequired ? 'danger' : 'info'">
            {{ row.isRequired ? '必填' : '选填' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="默认值" min-width="120px">
        <template slot-scope="{row}">
          <span>{{ row.defaultValue }}</span>
        </template>
      </el-table-column>
      <el-table-column label="排序" width="80px" align="center">
        <template slot-scope="{row}">
          <span>{{ row.sortOrder }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100px" align="center">
        <template slot-scope="{row}">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'">
            {{ row.status === 1 ? '有效' : '已删除' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="center" width="200" class-name="small-padding fixed-width">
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

    <el-dialog :title="textMap[dialogStatus]" :visible.sync="dialogFormVisible" width="600px">
      <el-form
        ref="dataForm"
        :rules="rules"
        :model="temp"
        label-position="left"
        label-width="100px"
      >
        <el-form-item label="所属分类" prop="categoryId">
          <el-select v-model="temp.categoryId" placeholder="请选择分类" style="width: 100%">
            <el-option
              v-for="item in categoryOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="属性名称" prop="attrName">
          <el-input v-model="temp.attrName" placeholder="请输入属性名称" />
        </el-form-item>
        <el-form-item label="属性类型" prop="attrType">
          <el-select v-model="temp.attrType" placeholder="请选择类型" style="width: 100%">
            <el-option label="单行文本" value="text" />
            <el-option label="多行文本" value="textarea" />
            <el-option label="单选" value="radio" />
            <el-option label="下拉选择" value="select" />
            <el-option label="日期" value="date" />
            <el-option label="时间" value="time" />
            <el-option label="日期时间" value="datetime" />
            <el-option label="数字" value="number" />
          </el-select>
        </el-form-item>
        <el-form-item label="是否必填">
          <el-switch v-model="temp.isRequired" :active-value="1" :inactive-value="0" />
        </el-form-item>
        <el-form-item label="默认值">
          <el-input v-model="temp.defaultValue" placeholder="请输入默认值" />
        </el-form-item>
        <el-form-item v-if="['radio', 'select'].includes(temp.attrType)" label="选项值">
          <el-input
            v-model="temp.options"
            type="textarea"
            :rows="3"
            placeholder="请输入选项值，使用 | 分隔，例如: 选项1|选项2|选项3"
          />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="temp.sortOrder" :min="0" />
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
import { getCustomAttrList, createCustomAttr, updateCustomAttr, deleteCustomAttr } from '@/api/custom-attr'
import { getCategoryList } from '@/api/category'
import Pagination from '@/components/Pagination'

export default {
  name: 'CustomAttrList',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 20,
        categoryId: undefined
      },
      categoryOptions: [],
      temp: {
        id: undefined,
        categoryId: undefined,
        attrName: '',
        attrType: 'text',
        isRequired: 0,
        defaultValue: '',
        options: '',
        sortOrder: 0
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑属性',
        create: '新增属性'
      },
      rules: {
        categoryId: [{ required: true, message: '请选择分类', trigger: 'change' }],
        attrName: [{ required: true, message: '属性名称必填', trigger: 'blur' }],
        attrType: [{ required: true, message: '请选择属性类型', trigger: 'change' }]
      },
      attrTypeMap: {
        'text': '单行文本',
        'textarea': '多行文本',
        'radio': '单选',
        'select': '下拉选择',
        'date': '日期',
        'time': '时间',
        'datetime': '日期时间',
        'number': '数字'
      }
    }
  },
  created() {
    this.getList()
    this.getCategoryOptions()
  },
  methods: {
    getList() {
      this.listLoading = true
      getCustomAttrList(this.listQuery).then(response => {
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
    handleFilter() {
      this.listQuery.page = 1
      this.getList()
    },
    resetTemp() {
      this.temp = {
        id: undefined,
        categoryId: undefined,
        attrName: '',
        attrType: 'text',
        isRequired: 0,
        defaultValue: '',
        options: '',
        sortOrder: 0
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
          createCustomAttr(this.temp).then(() => {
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
          updateCustomAttr(this.temp).then(() => {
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
      this.$confirm('确定要删除该自定义属性吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteCustomAttr({ id: row.id }).then(() => {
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

<style scoped>
.filter-item {
  margin-right: 10px;
}
</style>
