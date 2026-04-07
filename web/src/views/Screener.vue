<template>
  <div class="screener">
    <el-container>
      <el-header class="header">
        <div class="header-content">
          <h1 class="title">🎯 选股器</h1>
          <el-menu mode="horizontal" :default-active="activeMenu" router>
            <el-menu-item index="/dashboard">首页</el-menu-item>
            <el-menu-item index="/stocks">股票列表</el-menu-item>
            <el-menu-item index="/screener">选股器</el-menu-item>
          </el-menu>
        </div>
      </el-header>

      <el-main class="main-content">
        <el-row :gutter="20">
          <el-col :xs="24" :md="8">
            <el-card class="criteria-card">
              <template #header>
                <span>📋 筛选条件</span>
              </template>
              <el-form :model="criteria" label-width="120px">
                <el-form-item label="控股类型">
                  <el-checkbox-group v-model="criteria.controllerTypes">
                    <el-checkbox label="国资委">国资委</el-checkbox>
                    <el-checkbox label="央企">央企</el-checkbox>
                    <el-checkbox label="国企">国企</el-checkbox>
                  </el-checkbox-group>
                </el-form-item>

                <el-form-item label="控股层级">
                  <el-checkbox-group v-model="criteria.controllerLevels">
                    <el-checkbox label="国务院">国务院</el-checkbox>
                    <el-checkbox label="省级">省级</el-checkbox>
                  </el-checkbox-group>
                </el-form-item>

                <el-form-item label="市值范围(亿)">
                  <el-input-number v-model="criteria.minMarketCap" :min="0" :step="10" />
                  <span class="separator">-</span>
                  <el-input-number v-model="criteria.maxMarketCap" :min="0" :max="500" :step="10" />
                </el-form-item>

                <el-form-item label="行业">
                  <el-select v-model="criteria.industry" placeholder="全部行业" clearable>
                    <el-option label="石油化工" value="石油化工" />
                    <el-option label="电气设备" value="电气设备" />
                    <el-option label="军工" value="军工" />
                    <el-option label="钢铁" value="钢铁" />
                    <el-option label="煤炭" value="煤炭" />
                    <el-option label="电力" value="电力" />
                  </el-select>
                </el-form-item>

                <el-form-item label="军工企业">
                  <el-switch v-model="criteria.isMilitary" />
                </el-form-item>

                <el-form-item>
                  <el-button type="primary" @click="screenStocks" :loading="loading">
                    开始筛选
                  </el-button>
                  <el-button @click="resetCriteria">重置</el-button>
                </el-form-item>
              </el-form>
            </el-card>
          </el-col>

          <el-col :xs="24" :md="16">
            <el-card class="results-card">
              <template #header>
                <div class="card-header">
                  <span>📊 筛选结果</span>
                  <span class="result-count" v-if="results.length > 0">
                    共 {{ results.length }} 只股票
                  </span>
                </div>
              </template>

              <el-table :data="results" v-loading="loading" stripe v-if="results.length > 0">
                <el-table-column prop="code" label="股票代码" width="120">
                  <template #default="{ row }">
                    <el-link type="primary" @click="$router.push(`/stock/${row.code}`)">
                      {{ row.code }}
                    </el-link>
                  </template>
                </el-table-column>
                <el-table-column prop="name" label="股票名称" width="120" />
                <el-table-column prop="industry" label="行业" width="120">
                  <template #default="{ row }">
                    {{ row.industry || '-' }}
                  </template>
                </el-table-column>
                <el-table-column prop="marketCap" label="市值(亿)" width="120">
                  <template #default="{ row }">
                    {{ formatMarketCap(row.market_cap) }}
                  </template>
                </el-table-column>
                <el-table-column prop="controllerType" label="控股类型" width="100">
                  <template #default="{ row }">
                    <el-tag v-if="row.controller_type" :type="getControllerTypeTag(row.controller_type)">
                      {{ row.controller_type }}
                    </el-tag>
                    <span v-else>-</span>
                  </template>
                </el-table-column>
                <el-table-column prop="controllerLevel" label="控股层级" width="100">
                  <template #default="{ row }">
                    {{ row.controller_level || '-' }}
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="100">
                  <template #default="{ row }">
                    <el-button type="primary" size="small" @click="$router.push(`/stock/${row.code}`)">
                      查看
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>

              <el-empty v-else description="点击开始筛选按钮进行选股" />
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="principles-info">
          <el-col :span="24">
            <el-card>
              <template #header>
                <span>💡 选股原则说明</span>
              </template>
              <el-descriptions :column="2" border>
                <el-descriptions-item label="1. 国企央企控股">
                  国务院国资委控股的央企或省国资委控股的国企
                </el-descriptions-item>
                <el-descriptions-item label="2. 业绩增长">
                  四年内业绩爆发式增长5-10倍，或单年三倍以上增长
                </el-descriptions-item>
                <el-descriptions-item label="3. 军工企业">
                  产品或服务国内独一无二，业绩不亏损
                </el-descriptions-item>
                <el-descriptions-item label="4. 主营集中">
                  主营占比集中，专注于一个领域
                </el-descriptions-item>
                <el-descriptions-item label="5. 业务简单">
                  业务模式简单、可理解
                </el-descriptions-item>
                <el-descriptions-item label="6. 低价低位">
                  两年以上盘整，处于相对低位
                </el-descriptions-item>
                <el-descriptions-item label="7. 小市值">
                  市值尽量小于200亿元
                </el-descriptions-item>
                <el-descriptions-item label="8. 独特优势">
                  行业内有独特竞争优势
                </el-descriptions-item>
              </el-descriptions>
            </el-card>
          </el-col>
        </el-row>
      </el-main>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { screenerApi } from '../api/stock'
import type { Stock, ScreenerCriteria } from '../api/stock'

const activeMenu = ref('/screener')
const loading = ref(false)
const results = ref<Stock[]>([])

const criteria = reactive({
  controllerTypes: [] as string[],
  controllerLevels: [] as string[],
  minMarketCap: 0,
  maxMarketCap: 200,
  industry: '',
  isMilitary: false
})

onMounted(async () => {
  await screenStocks()
})

async function screenStocks() {
  loading.value = true

  const params: ScreenerCriteria = {}

  if (criteria.controllerTypes.length > 0) {
    params.controller_types = criteria.controllerTypes
  }
  if (criteria.controllerLevels.length > 0) {
    params.controller_levels = criteria.controllerLevels
  }
  if (criteria.minMarketCap > 0) {
    params.min_market_cap = criteria.minMarketCap * 1e8
  }
  if (criteria.maxMarketCap > 0) {
    params.max_market_cap = criteria.maxMarketCap * 1e8
  }
  if (criteria.industry) {
    params.industries = [criteria.industry]
  }
  if (criteria.isMilitary) {
    params.is_military = true
  }

  try {
    const res: any = await screenerApi.screenStocks(params)
    results.value = res.stocks || []
  } catch (error) {
    console.error('Screen failed:', error)
    results.value = []
  } finally {
    loading.value = false
  }
}

function resetCriteria() {
  criteria.controllerTypes = []
  criteria.controllerLevels = []
  criteria.minMarketCap = 0
  criteria.maxMarketCap = 200
  criteria.industry = ''
  criteria.isMilitary = false
  screenStocks()
}

function formatMarketCap(marketCap: number): string {
  if (!marketCap) return '-'
  return (marketCap / 1e8).toFixed(2)
}

function getControllerTypeTag(type_: string): string {
  switch (type_) {
    case '国资委': return 'danger'
    case '央企': return 'warning'
    case '国企': return 'success'
    default: return 'info'
  }
}
</script>

<style scoped>
.screener {
  width: 100%;
  min-height: 100vh;
  background: #f5f7fa;
}

.header {
  background: white;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.header-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 100%;
}

.title {
  margin: 0;
  font-size: 1.5rem;
  color: #333;
}

.main-content {
  padding: 20px;
}

.criteria-card {
  margin-bottom: 20px;
}

.results-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.result-count {
  color: #409eff;
  font-weight: bold;
}

.separator {
  margin: 0 10px;
  color: #909399;
}

.principles-info {
  margin-top: 20px;
}
</style>
