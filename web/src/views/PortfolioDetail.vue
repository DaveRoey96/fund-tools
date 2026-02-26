<template>
  <div class="portfolio-detail">
    <div class="header">
      <h2>{{ portfolio.name }} 
        <el-tag v-if="portfolio.type === 'asset_allocation'" type="success" size="small">资产配置</el-tag>
        <el-tag v-else type="info" size="small">自由组合</el-tag>
      </h2>
      <div class="actions">
        <el-button @click="showEditPortfolioDialog = true">
          <el-icon><Edit /></el-icon>
          编辑组合
        </el-button>
        <el-button type="primary" v-if="portfolio.type === 'free'" @click="showAddPositionDialog = true">
          <el-icon><Plus /></el-icon>
          添加基金
        </el-button>
        <el-button type="primary" v-else @click="showAddAssetDialog = true">
          <el-icon><Plus /></el-icon>
          添加资产
        </el-button>
      </div>
    </div>
    
    <el-descriptions :column="2" border>
      <el-descriptions-item label="组合名称">{{ portfolio.name }}</el-descriptions-item>
      <el-descriptions-item label="再平衡频率">{{ getRebalanceFreqText(portfolio.rebalance_freq) }}</el-descriptions-item>
      <el-descriptions-item label="创建时间">{{ portfolio.created_at }}</el-descriptions-item>
      <el-descriptions-item label="描述">{{ portfolio.description }}</el-descriptions-item>
    </el-descriptions>
    
    <!-- 自由组合：持仓列表 -->
    <div class="positions-section" v-if="portfolio.type === 'free' || !portfolio.type">
      <h3>持仓列表</h3>
      <el-table :data="portfolio.positions" style="width: 100%">
        <el-table-column prop="fund_code" label="基金代码" width="120"></el-table-column>
        <el-table-column label="基金名称">
          <template #default="scope">
            {{ scope.row.fund_name || scope.row.fund_code }}
          </template>
        </el-table-column>
        <el-table-column prop="weight" label="权重" width="120">
          <template #default="scope">
            {{ (scope.row.weight * 100).toFixed(2) }}%
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="scope">
            <el-button size="small" @click="editPosition(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="removePosition(scope.row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="weight-summary" v-if="portfolio.positions && portfolio.positions.length > 0">
        <el-alert 
          :title="`总权重: ${(totalWeight * 100).toFixed(2)}%`" 
          :type="weightStatus.type"
          :closable="false"
          show-icon
        >
        </el-alert>
      </div>
    </div>
    
    <!-- 资产配置组合：资产列表 -->
    <div class="assets-section" v-if="portfolio.type === 'asset_allocation'">
      <h3>资产配置</h3>
      <div class="asset-list">
        <el-card v-for="asset in portfolio.assets" :key="asset.id" class="asset-card">
          <template #header>
            <div class="asset-header">
              <span class="asset-name">{{ getAssetNameText(asset.asset_name) }}</span>
              <span class="asset-weight">{{ (asset.asset_weight * 100).toFixed(1) }}%</span>
              <el-button size="small" type="primary" link @click="openAddAssetFundDialog(asset)">
                <el-icon><Plus /></el-icon> 添加基金
              </el-button>
              <el-button size="small" link @click="editAsset(asset)">编辑</el-button>
              <el-button size="small" type="danger" link @click="deleteAsset(asset.id)">删除</el-button>
            </div>
          </template>
          <div class="asset-info">
            <el-tag size="small">策略: {{ getStrategyText(asset.strategy) }}</el-tag>
            <el-tag size="small">平衡: {{ getRebalanceFreqText(asset.rebalance_freq) }}</el-tag>
          </div>
          <el-table :data="asset.funds" size="small" class="asset-funds-table">
            <el-table-column prop="fund_code" label="基金代码" width="100"></el-table-column>
            <el-table-column prop="fund_name" label="基金名称"></el-table-column>
            <el-table-column prop="weight" label="资产内权重" width="100">
              <template #default="scope">
                {{ (scope.row.weight * 100).toFixed(1) }}%
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="scope">
                <el-button size="small" link @click="editAssetFund(scope.row)">编辑</el-button>
                <el-button size="small" type="danger" link @click="deleteAssetFund(scope.row.id)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </div>
      
      <el-alert 
        v-if="portfolio.assets && portfolio.assets.length > 0"
        :title="`已配置 ${portfolio.assets.length} 个资产，总比例: ${(totalAssetWeight * 100).toFixed(1)}%`" 
        :type="assetWeightStatus.type"
        :closable="false"
        show-icon
        style="margin-top: 16px;"
      />
    </div>
    
    <!-- 添加持仓对话框（自由组合） -->
    <el-dialog v-model="showAddPositionDialog" title="添加基金持仓" width="500px">
      <el-form :model="newPosition" label-width="100px">
        <el-form-item label="基金代码">
          <el-select 
            v-model="newPosition.fund_code" 
            placeholder="请选择基金"
            filterable
            remote
            :remote-method="searchFunds"
            :loading="searchingFunds"
          >
            <el-option
              v-for="fund in fundOptions"
              :key="fund.code"
              :label="`${fund.code} - ${fund.name}`"
              :value="fund.code"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="权重比例">
          <el-input-number 
            v-model="newPosition.weightPercent" 
            :min="0" 
            :max="100" 
            :step="1"
          ></el-input-number>
          <span class="weight-percent">{{ newPosition.weightPercent }}%</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddPositionDialog = false">取消</el-button>
        <el-button type="primary" @click="addPosition">添加</el-button>
      </template>
    </el-dialog>
    
    <!-- 编辑持仓对话框 -->
    <el-dialog v-model="showEditPositionDialog" title="编辑基金持仓" width="500px">
      <el-form :model="editPositionForm" label-width="100px">
        <el-form-item label="权重比例">
          <el-input-number 
            v-model="editPositionForm.weightPercent" 
            :min="0" 
            :max="100" 
            :step="1"
          ></el-input-number>
          <span class="weight-percent">{{ editPositionForm.weightPercent }}%</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditPositionDialog = false">取消</el-button>
        <el-button type="primary" @click="updatePosition">保存</el-button>
      </template>
    </el-dialog>
    
    <!-- 添加资产对话框 -->
    <el-dialog v-model="showAddAssetDialog" title="添加资产" width="500px">
      <el-form :model="newAsset" label-width="100px">
        <el-form-item label="资产类型">
          <el-select v-model="newAsset.asset_name" placeholder="请选择资产类型">
            <el-option label="权益（股票）" value="equity"></el-option>
            <el-option label="债券" value="bond"></el-option>
            <el-option label="现金" value="cash"></el-option>
            <el-option label="黄金" value="gold"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="目标比例">
          <el-input-number 
            v-model="newAsset.assetWeightPercent" 
            :min="0" 
            :max="100" 
            :step="1"
          ></el-input-number>
          <span class="weight-percent">{{ newAsset.assetWeightPercent }}%</span>
        </el-form-item>
        <el-form-item label="池内策略">
          <el-select v-model="newAsset.strategy" placeholder="请选择策略">
            <el-option label="固定比例" value="fixed"></el-option>
            <el-option label="估值轮动" value="valuation"></el-option>
            <el-option label="自定义（预留）" value="opencode"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="再平衡">
          <el-select v-model="newAsset.rebalance_freq" placeholder="请选择">
            <el-option label="不复位" value="none"></el-option>
            <el-option label="季度" value="quarterly"></el-option>
            <el-option label="半年" value="semiannual"></el-option>
            <el-option label="年度" value="annual"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddAssetDialog = false">取消</el-button>
        <el-button type="primary" @click="addAsset">添加</el-button>
      </template>
    </el-dialog>
    
    <!-- 编辑资产对话框 -->
    <el-dialog v-model="showEditAssetDialog" title="编辑资产" width="500px">
      <el-form :model="editAssetForm" label-width="100px">
        <el-form-item label="目标比例">
          <el-input-number 
            v-model="editAssetForm.assetWeightPercent" 
            :min="0" 
            :max="100" 
            :step="1"
          ></el-input-number>
          <span class="weight-percent">{{ editAssetForm.assetWeightPercent }}%</span>
        </el-form-item>
        <el-form-item label="池内策略">
          <el-select v-model="editAssetForm.strategy" placeholder="请选择策略">
            <el-option label="固定比例" value="fixed"></el-option>
            <el-option label="估值轮动" value="valuation"></el-option>
            <el-option label="自定义（预留）" value="opencode"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="再平衡">
          <el-select v-model="editAssetForm.rebalance_freq" placeholder="请选择">
            <el-option label="不复位" value="none"></el-option>
            <el-option label="季度" value="quarterly"></el-option>
            <el-option label="半年" value="semiannual"></el-option>
            <el-option label="年度" value="annual"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditAssetDialog = false">取消</el-button>
        <el-button type="primary" @click="updateAsset">保存</el-button>
      </template>
    </el-dialog>
    
    <!-- 添加资产内的基金对话框 -->
    <el-dialog v-model="showAddAssetFundDialogFlag" title="添加基金" width="500px">
      <el-form :model="newAssetFund" label-width="100px">
        <el-form-item label="基金代码">
          <el-select 
            v-model="newAssetFund.fund_code" 
            placeholder="请选择基金"
            filterable
            remote
            :remote-method="searchFunds"
            :loading="searchingFunds"
          >
            <el-option
              v-for="fund in fundOptions"
              :key="fund.code"
              :label="`${fund.code} - ${fund.name}`"
              :value="fund.code"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="资产内权重">
          <el-input-number 
            v-model="newAssetFund.weightPercent" 
            :min="0" 
            :max="100" 
            :step="1"
          ></el-input-number>
          <span class="weight-percent">{{ newAssetFund.weightPercent }}%</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddAssetFundDialogFlag = false">取消</el-button>
        <el-button type="primary" @click="addAssetFund">添加</el-button>
      </template>
    </el-dialog>
    
    <!-- 编辑资产内的基金对话框 -->
    <el-dialog v-model="showEditAssetFundDialog" title="编辑基金" width="500px">
      <el-form :model="editAssetFundForm" label-width="100px">
        <el-form-item label="资产内权重">
          <el-input-number 
            v-model="editAssetFundForm.weightPercent" 
            :min="0" 
            :max="100" 
            :step="1"
          ></el-input-number>
          <span class="weight-percent">{{ editAssetFundForm.weightPercent }}%</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditAssetFundDialog = false">取消</el-button>
        <el-button type="primary" @click="updateAssetFund">保存</el-button>
      </template>
    </el-dialog>
    
    <!-- 编辑组合对话框 -->
    <el-dialog v-model="showEditPortfolioDialog" title="编辑组合" width="500px">
      <el-form :model="editPortfolioForm" label-width="100px">
        <el-form-item label="组合名称">
          <el-input v-model="editPortfolioForm.name"></el-input>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="editPortfolioForm.description" type="textarea" :rows="3"></el-input>
        </el-form-item>
        <el-form-item label="再平衡频率">
          <el-select v-model="editPortfolioForm.rebalance_freq" placeholder="请选择">
            <el-option label="不复位" value="none"></el-option>
            <el-option label="季度" value="quarterly"></el-option>
            <el-option label="半年" value="semiannual"></el-option>
            <el-option label="年度" value="annual"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditPortfolioDialog = false">取消</el-button>
        <el-button type="primary" @click="updatePortfolio">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'PortfolioDetail',
  data() {
    return {
      portfolio: {},
      showAddPositionDialog: false,
      showEditPositionDialog: false,
      showEditPortfolioDialog: false,
      showAddAssetDialog: false,
      showEditAssetDialog: false,
      showAddAssetFundDialog: false,
      showAddAssetFundDialogFlag: false,
      showEditAssetFundDialog: false,
      searchingFunds: false,
      fundOptions: [],
      newPosition: { fund_code: '', weightPercent: 0, weight: 0 },
      editPositionForm: { id: null, weightPercent: 0, weight: 0 },
      editPortfolioForm: { id: null, name: '', description: '', rebalance_freq: 'quarterly' },
      newAsset: { asset_name: '', assetWeightPercent: 0, strategy: 'fixed', rebalance_freq: 'quarterly' },
      editAssetForm: { id: null, assetWeightPercent: 0, strategy: 'fixed', rebalance_freq: 'quarterly' },
      currentAssetId: null,
      newAssetFund: { fund_code: '', weightPercent: 0 },
      editAssetFundForm: { id: null, weightPercent: 0 }
    }
  },
  computed: {
    totalWeight() {
      if (!this.portfolio.positions) return 0
      return this.portfolio.positions.reduce((sum, p) => sum + p.weight, 0)
    },
    totalAssetWeight() {
      if (!this.portfolio.assets) return 0
      return this.portfolio.assets.reduce((sum, a) => sum + a.asset_weight, 0)
    },
    weightStatus() {
      const total = this.totalWeight
      if (total >= 0.99 && total <= 1.01) return { type: 'success' }
      if (total > 1.01) return { type: 'error' }
      return { type: 'warning' }
    },
    assetWeightStatus() {
      const total = this.totalAssetWeight
      if (total >= 0.99 && total <= 1.01) return { type: 'success' }
      if (total > 1.01) return { type: 'error' }
      return { type: 'warning' }
    }
  },
  mounted() {
    this.loadPortfolio()
  },
  methods: {
    async loadPortfolio() {
      try {
        const response = await axios.get(`/api/v1/portfolios/${this.$route.params.id}`)
        this.portfolio = response.data
      } catch (error) {
        this.$message.error('加载组合信息失败')
      }
    },
    
    async searchFunds(query) {
      if (!query) { this.fundOptions = []; return }
      this.searchingFunds = true
      try {
        const response = await axios.get('/api/v1/funds/search', { params: { keyword: query } })
        this.fundOptions = response.data
      } catch (error) {
        this.$message.error('搜索基金失败')
      } finally {
        this.searchingFunds = false
      }
    },
    
    async addPosition() {
      this.newPosition.weight = this.newPosition.weightPercent / 100
      const selectedFund = this.fundOptions.find(f => f.code === this.newPosition.fund_code)
      try {
        await axios.post(`/api/v1/portfolios/${this.portfolio.id}/positions`, {
          fund_code: this.newPosition.fund_code,
          fund_name: selectedFund ? selectedFund.name : this.newPosition.fund_code,
          weight: this.newPosition.weight
        })
        this.$message.success('添加成功')
        this.showAddPositionDialog = false
        this.newPosition = { fund_code: '', weightPercent: 0, weight: 0 }
        this.loadPortfolio()
      } catch (error) {
        this.$message.error('添加失败: ' + (error.response?.data?.error || error.message))
      }
    },
    
    editPosition(position) {
      this.editPositionForm = { id: position.id, weightPercent: position.weight * 100, weight: position.weight }
      this.showEditPositionDialog = true
    },
    
    async updatePosition() {
      this.editPositionForm.weight = this.editPositionForm.weightPercent / 100
      try {
        await axios.put(`/api/v1/portfolios/positions/${this.editPositionForm.id}`, { weight: this.editPositionForm.weight })
        this.$message.success('更新成功')
        this.showEditPositionDialog = false
        this.loadPortfolio()
      } catch (error) {
        this.$message.error('更新失败')
      }
    },
    
    async removePosition(positionId) {
      try {
        await this.$confirm('确定删除？', '提示', { type: 'warning' })
        await axios.delete(`/api/v1/portfolios/positions/${positionId}`)
        this.$message.success('删除成功')
        this.loadPortfolio()
      } catch (error) {
        if (error !== 'cancel') this.$message.error('删除失败')
      }
    },
    
    async addAsset() {
      try {
        await axios.post(`/api/v1/portfolios/${this.portfolio.id}/assets`, {
          asset_name: this.newAsset.asset_name,
          asset_weight: this.newAsset.assetWeightPercent / 100,
          strategy: this.newAsset.strategy,
          rebalance_freq: this.newAsset.rebalance_freq
        })
        this.$message.success('添加成功')
        this.showAddAssetDialog = false
        this.newAsset = { asset_name: '', assetWeightPercent: 0, strategy: 'fixed', rebalance_freq: 'quarterly' }
        this.loadPortfolio()
      } catch (error) {
        this.$message.error('添加失败')
      }
    },
    
    editAsset(asset) {
      this.editAssetForm = {
        id: asset.id,
        assetWeightPercent: asset.asset_weight * 100,
        strategy: asset.strategy || 'fixed',
        rebalance_freq: asset.rebalance_freq || 'quarterly'
      }
      this.showEditAssetDialog = true
    },
    
    async updateAsset() {
      try {
        await axios.put(`/api/v1/portfolios/assets/${this.editAssetForm.id}`, {
          asset_weight: this.editAssetForm.assetWeightPercent / 100,
          strategy: this.editAssetForm.strategy,
          rebalance_freq: this.editAssetForm.rebalance_freq
        })
        this.$message.success('更新成功')
        this.showEditAssetDialog = false
        this.loadPortfolio()
      } catch (error) {
        this.$message.error('更新失败')
      }
    },
    
    async deleteAsset(assetId) {
      try {
        await this.$confirm('删除资产将同时删除其下的所有基金，确定？', '提示', { type: 'warning' })
        await axios.delete(`/api/v1/portfolios/assets/${assetId}`)
        this.$message.success('删除成功')
        this.loadPortfolio()
      } catch (error) {
        if (error !== 'cancel') this.$message.error('删除失败')
      }
    },
    
    openAddAssetFundDialog(asset) {
      this.currentAssetId = asset.id
      this.newAssetFund = { fund_code: '', weightPercent: 0 }
      this.showAddAssetFundDialogFlag = true
    },
    
    async addAssetFund() {
      const selectedFund = this.fundOptions.find(f => f.code === this.newAssetFund.fund_code)
      try {
        await axios.post(`/api/v1/portfolios/assets/${this.currentAssetId}/funds`, {
          fund_code: this.newAssetFund.fund_code,
          fund_name: selectedFund ? selectedFund.name : this.newAssetFund.fund_code,
          weight: this.newAssetFund.weightPercent / 100
        })
        this.$message.success('添加成功')
        this.showAddAssetFundDialogFlag = false
        this.loadPortfolio()
      } catch (error) {
        this.$message.error('添加失败')
      }
    },
    
    editAssetFund(fund) {
      this.editAssetFundForm = { id: fund.id, weightPercent: fund.weight * 100 }
      this.showEditAssetFundDialog = true
    },
    
    async updateAssetFund() {
      try {
        await axios.put(`/api/v1/portfolios/asset-funds/${this.editAssetFundForm.id}`, {
          weight: this.editAssetFundForm.weightPercent / 100
        })
        this.$message.success('更新成功')
        this.showEditAssetFundDialog = false
        this.loadPortfolio()
      } catch (error) {
        this.$message.error('更新失败')
      }
    },
    
    async deleteAssetFund(fundId) {
      try {
        await this.$confirm('确定删除？', '提示', { type: 'warning' })
        await axios.delete(`/api/v1/portfolios/asset-funds/${fundId}`)
        this.$message.success('删除成功')
        this.loadPortfolio()
      } catch (error) {
        if (error !== 'cancel') this.$message.error('删除失败')
      }
    },
    
    async updatePortfolio() {
      try {
        await axios.put(`/api/v1/portfolios/${this.portfolio.id}`, {
          name: this.editPortfolioForm.name,
          description: this.editPortfolioForm.description,
          rebalance_freq: this.editPortfolioForm.rebalance_freq
        })
        this.$message.success('更新成功')
        this.showEditPortfolioDialog = false
        this.loadPortfolio()
      } catch (error) {
        this.$message.error('更新失败')
      }
    },
    
    editPortfolio() {
      this.editPortfolioForm = {
        id: this.portfolio.id,
        name: this.portfolio.name,
        description: this.portfolio.description || '',
        rebalance_freq: this.portfolio.rebalance_freq || 'quarterly'
      }
      this.showEditPortfolioDialog = true
    },
    
    getRebalanceFreqText(freq) {
      const map = { 'quarterly': '季度', 'semiannual': '半年', 'annual': '年度', 'none': '不复位' }
      return map[freq] || freq
    },
    getAssetNameText(name) {
      const map = { 'equity': '权益（股票）', 'bond': '债券', 'cash': '现金', 'gold': '黄金' }
      return map[name] || name
    },
    getStrategyText(strategy) {
      const map = { 'fixed': '固定比例', 'valuation': '估值轮动', 'opencode': '自定义' }
      return map[strategy] || strategy
    }
  }
}
</script>

<style scoped>
.portfolio-detail { background: white; padding: 20px; border-radius: 4px; }
.header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
.positions-section, .assets-section { margin-top: 30px; }
.positions-section h3, .assets-section h3 { margin-bottom: 15px; }
.weight-summary { margin-top: 15px; }
.weight-percent { margin-left: 10px; color: #666; }
.asset-list { display: flex; flex-direction: column; gap: 16px; }
.asset-card { margin-bottom: 16px; }
.asset-header { display: flex; align-items: center; gap: 12px; }
.asset-name { font-weight: 600; flex: 1; }
.asset-weight { font-size: 18px; font-weight: 700; color: #409EFF; }
.asset-info { margin: 12px 0; display: flex; gap: 8px; }
.asset-funds-table { margin-top: 12px; }
</style>
