<template>
  <div class="portfolio-list">
    <div class="header-actions">
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        创建组合
      </el-button>
    </div>
    
    <el-table :data="portfolios" style="width: 100%">
      <el-table-column prop="name" label="组合名称" width="200"></el-table-column>
      <el-table-column prop="type" label="类型" width="120">
        <template #default="scope">
          <el-tag v-if="scope.row.type === 'asset_allocation'" type="success">资产配置</el-tag>
          <el-tag v-else type="info">自由组合</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="description" label="描述"></el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180"></el-table-column>
      <el-table-column label="操作" width="280">
        <template #default="scope">
          <el-button size="small" @click="viewPortfolio(scope.row.id)">查看</el-button>
          <el-button size="small" type="primary" @click="runBacktest(scope.row.id)">回测</el-button>
          <el-button size="small" type="warning" @click="openCopyDialog(scope.row)">复制</el-button>
          <el-button size="small" type="danger" @click="deletePortfolio(scope.row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    
    <!-- 创建组合对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建投资组合" width="500px">
      <el-form :model="newPortfolio" label-width="80px">
        <el-form-item label="组合类型">
          <el-radio-group v-model="newPortfolio.type" @change="handleTypeChange">
            <el-radio label="free">自由组合</el-radio>
            <el-radio label="asset_allocation">资产配置组合</el-radio>
          </el-radio-group>
          <div class="type-tip">
            {{ newPortfolio.type === 'free' ? '随意选择基金，设置每只基金的比例' : '按大类资产配置（股票/债券/现金/黄金），每类下可添加多只基金' }}
          </div>
        </el-form-item>
        <el-form-item label="组合名称">
          <el-input v-model="newPortfolio.name" placeholder="请输入组合名称"></el-input>
        </el-form-item>
        <el-form-item label="组合描述">
          <el-input 
            v-model="newPortfolio.description" 
            type="textarea" 
            placeholder="请输入组合描述"
          ></el-input>
        </el-form-item>
        <el-form-item label="再平衡" v-if="newPortfolio.type === 'free'">
          <el-select v-model="newPortfolio.rebalance_freq" placeholder="请选择再平衡频率">
            <el-option label="不复位" value="none"></el-option>
            <el-option label="季度" value="quarterly"></el-option>
            <el-option label="半年" value="semiannual"></el-option>
            <el-option label="年度" value="annual"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="资产平衡" v-if="newPortfolio.type === 'asset_allocation'">
          <el-select v-model="newPortfolio.rebalance_freq" placeholder="请选择资产平衡频率">
            <el-option label="不复位" value="none"></el-option>
            <el-option label="季度" value="quarterly"></el-option>
            <el-option label="半年" value="semiannual"></el-option>
            <el-option label="年度" value="annual"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createPortfolio">创建</el-button>
      </template>
    </el-dialog>

    <!-- 复制组合对话框 -->
    <el-dialog v-model="showCopyDialog" title="复制投资组合" width="500px">
      <el-form :model="copyPortfolio" label-width="80px">
        <el-form-item label="原组合">
          <el-input :value="copyPortfolio.originalName" disabled></el-input>
        </el-form-item>
        <el-form-item label="组合类型">
          <el-input :value="copyPortfolio.type === 'asset_allocation' ? '资产配置组合' : '自由组合'" disabled></el-input>
        </el-form-item>
        <el-form-item label="组合名称">
          <el-input v-model="copyPortfolio.name" placeholder="请输入新组合名称"></el-input>
        </el-form-item>
        <el-form-item label="组合描述">
          <el-input 
            v-model="copyPortfolio.description" 
            type="textarea" 
            placeholder="请输入组合描述"
          ></el-input>
        </el-form-item>
        <el-form-item label="再平衡" v-if="copyPortfolio.type === 'free'">
          <el-select v-model="copyPortfolio.rebalance_freq" placeholder="请选择再平衡频率">
            <el-option label="不复位" value="none"></el-option>
            <el-option label="季度" value="quarterly"></el-option>
            <el-option label="半年" value="semiannual"></el-option>
            <el-option label="年度" value="annual"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="资产平衡" v-if="copyPortfolio.type === 'asset_allocation'">
          <el-select v-model="copyPortfolio.rebalance_freq" placeholder="请选择资产平衡频率">
            <el-option label="不复位" value="none"></el-option>
            <el-option label="季度" value="quarterly"></el-option>
            <el-option label="半年" value="semiannual"></el-option>
            <el-option label="年度" value="annual"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCopyDialog = false">取消</el-button>
        <el-button type="primary" @click="copyPortfolioConfirm">确定复制</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'PortfolioList',
  data() {
    return {
      portfolios: [],
      showCreateDialog: false,
      showCopyDialog: false,
      newPortfolio: {
        name: '',
        description: '',
        type: 'free',
        rebalance_freq: 'quarterly'
      },
      copyPortfolio: {
        originalId: null,
        originalName: '',
        name: '',
        description: '',
        type: 'free',
        rebalance_freq: 'quarterly'
      }
    }
  },
  mounted() {
    this.loadPortfolios()
  },
  methods: {
    async loadPortfolios() {
      try {
        const response = await axios.get('/api/v1/portfolios')
        this.portfolios = response.data
      } catch (error) {
        this.$message.error('加载组合列表失败')
      }
    },
    
    handleTypeChange() {
      this.newPortfolio.rebalance_freq = 'quarterly'
    },
    
    async createPortfolio() {
      if (!this.newPortfolio.name) {
        this.$message.warning('请输入组合名称')
        return
      }
      try {
        await axios.post('/api/v1/portfolios', this.newPortfolio)
        this.$message.success('组合创建成功')
        this.showCreateDialog = false
        this.newPortfolio = { name: '', description: '', type: 'free', rebalance_freq: 'quarterly' }
        this.loadPortfolios()
      } catch (error) {
        this.$message.error('创建组合失败')
      }
    },
    
    viewPortfolio(id) {
      this.$router.push(`/portfolios/${id}`)
    },
    
    runBacktest(id) {
      this.$router.push(`/backtest/${id}`)
    },
    
    async deletePortfolio(id) {
      try {
        await this.$confirm('确定要删除这个组合吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await axios.delete(`/api/v1/portfolios/${id}`)
        this.$message.success('删除成功')
        this.loadPortfolios()
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('删除失败')
        }
      }
    },

    openCopyDialog(row) {
      this.copyPortfolio = {
        originalId: row.id,
        originalName: row.name,
        name: row.name + '_副本',
        description: row.description,
        type: row.type || 'free',
        rebalance_freq: row.rebalance_freq || 'quarterly'
      }
      this.showCopyDialog = true
    },

    async copyPortfolioConfirm() {
      if (!this.copyPortfolio.name) {
        this.$message.warning('请输入组合名称')
        return
      }
      try {
        await axios.post(`/api/v1/portfolios/${this.copyPortfolio.originalId}/copy`, {
          name: this.copyPortfolio.name
        })
        this.$message.success('复制成功')
        this.showCopyDialog = false
        this.loadPortfolios()
      } catch (error) {
        this.$message.error('复制失败')
      }
    }
  }
}
</script>

<style scoped>
.portfolio-list {
  background: white;
  padding: 20px;
  border-radius: 4px;
}

.header-actions {
  margin-bottom: 20px;
  text-align: right;
}

.type-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>