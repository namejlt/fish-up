<template>
  <div class="dashboard">
    <el-container>
      <el-header class="header">
        <div class="header-content">
          <h1 class="title">📈 A股国企央企股票分析系统</h1>
          <el-menu mode="horizontal" :default-active="activeMenu" router>
            <el-menu-item index="/dashboard">首页</el-menu-item>
            <el-menu-item index="/stocks">股票列表</el-menu-item>
            <el-menu-item index="/screener">选股器</el-menu-item>
          </el-menu>
        </div>
      </el-header>

      <el-main class="main-content">
        <el-row :gutter="20">
          <el-col :span="24">
            <el-card class="intro-card">
              <template #header>
                <h2>💡 系统简介</h2>
              </template>
              <p>本系统专注于A股国企央企的价值投资分析，基于八大选股原则，结合AI大模型分析能力，帮助投资者筛选优质标的。</p>
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="principles-row">
          <el-col :span="24">
            <h2 class="section-title">🎯 八大选股原则</h2>
          </el-col>
          <el-col :xs="24" :sm="12" :md="6" v-for="principle in principles" :key="principle.id">
            <el-card class="principle-card" shadow="hover">
              <template #header>
                <span class="principle-title">{{ principle.id }}. {{ principle.name }}</span>
              </template>
              <div class="principle-content">
                <p>{{ principle.summary }}</p>
                <el-tag type="info">权重: {{ principle.weight }}%</el-tag>
              </div>
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="stats-row">
          <el-col :xs="12" :sm="6">
            <el-card class="stat-card">
              <div class="stat-value">{{ stats.totalStocks }}</div>
              <div class="stat-label">股票总数</div>
            </el-card>
          </el-col>
          <el-col :xs="12" :sm="6">
            <el-card class="stat-card">
              <div class="stat-value">{{ stats.stateOwned }}</div>
              <div class="stat-label">国企央企</div>
            </el-card>
          </el-col>
          <el-col :xs="12" :sm="6">
            <el-card class="stat-card">
              <div class="stat-value">{{ stats.military }}</div>
              <div class="stat-label">军工企业</div>
            </el-card>
          </el-col>
          <el-col :xs="12" :sm="6">
            <el-card class="stat-card">
              <div class="stat-value">{{ stats.smallCap }}</div>
              <div class="stat-label">小市值 (&lt;200亿)</div>
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="action-row">
          <el-col :span="24">
            <el-card class="action-card">
              <template #header>
                <h3>🚀 快速开始</h3>
              </template>
              <el-space wrap>
                <el-button type="primary" size="large" @click="$router.push('/stocks')">
                  查看全部股票
                </el-button>
                <el-button type="success" size="large" @click="$router.push('/screener')">
                  使用选股器
                </el-button>
                <el-button type="warning" size="large" @click="loadSampleData">
                  加载示例数据
                </el-button>
              </el-space>
            </el-card>
          </el-col>
        </el-row>
      </el-main>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useStockStore } from '../stores/stock'
import { stockApi } from '../api/stock'

const store = useStockStore()
const activeMenu = ref('/dashboard')

const principles = ref([
  { id: 1, name: '国企央企控股', weight: 20, summary: '国务院国资委控股的央企或省国资委控股的国企' },
  { id: 2, name: '业绩增长要求', weight: 25, summary: '四年内业绩爆发式增长5-10倍，或单年三倍以上增长' },
  { id: 3, name: '军工企业标准', weight: 10, summary: '军工企业产品或服务国内独一无二，业绩不亏损' },
  { id: 4, name: '主营集中度', weight: 10, summary: '主营占比集中，专注于一个领域' },
  { id: 5, name: '业务模式简单', weight: 5, summary: '业务模式简单、可理解' },
  { id: 6, name: '低价低位', weight: 10, summary: '低价低位，两年以上盘整' },
  { id: 7, name: '市值要求', weight: 10, summary: '市值尽量小于200亿元' },
  { id: 8, name: '行业独特优势', weight: 10, summary: '行业内有独特竞争优势' }
])

const stats = ref({
  totalStocks: 0,
  stateOwned: 0,
  military: 0,
  smallCap: 0
})

onMounted(async () => {
  try {
    await store.fetchPrinciples()
    await store.fetchStocks(1, 100)
    calculateStats()
  } catch (error) {
    console.error('Failed to load data:', error)
  }
})

function calculateStats() {
  const stocks = store.stocks
  stats.value = {
    totalStocks: stocks.length,
    stateOwned: stocks.filter(s => s.controller_type === '国资委' || s.controller_type === '央企' || s.controller_type === '国企').length,
    military: stocks.filter(s => s.is_military).length,
    smallCap: stocks.filter(s => s.market_cap > 0 && s.market_cap <= 200 * 1e8).length
  }
}

async function loadSampleData() {
  const sampleStocks = [
    { code: '600028', name: '中国石化', industry: '石油化工', market_cap: 65 * 1e8, controller_type: '国资委', controller_level: '国务院', main_business: '石油勘探开发、炼油化工', business_summary: '中国石化是全球最大的石油化工企业之一' },
    { code: '601857', name: '中国石油', industry: '石油天然气', market_cap: 125 * 1e8, controller_type: '国资委', controller_level: '国务院', main_business: '油气勘探开发、炼油化工', business_summary: '中国石油是中国最大的油气生产和供应商' },
    { code: '600089', name: '特变电工', industry: '电气设备', market_cap: 45 * 1e8, controller_type: '国企', controller_level: '省级', main_business: '变压器、电缆', business_summary: '国内最大的变压器生产企业' }
  ]
  console.log('Sample data ready:', sampleStocks)
  store.stocks = sampleStocks as any
  calculateStats()
}
</script>

<style scoped>
.dashboard {
  width: 100%;
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.header {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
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

.intro-card {
  margin-bottom: 20px;
}

.intro-card h2 {
  margin: 0;
  color: #409eff;
}

.intro-card p {
  font-size: 1rem;
  line-height: 1.8;
  color: #666;
}

.section-title {
  color: white;
  margin: 20px 0;
  font-size: 1.5rem;
}

.principles-row {
  margin-bottom: 20px;
}

.principle-card {
  margin-bottom: 20px;
  transition: transform 0.3s;
}

.principle-card:hover {
  transform: translateY(-5px);
}

.principle-title {
  font-weight: bold;
  color: #409eff;
}

.principle-content p {
  color: #666;
  margin-bottom: 10px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  text-align: center;
  padding: 20px;
  background: rgba(255, 255, 255, 0.9);
}

.stat-value {
  font-size: 2.5rem;
  font-weight: bold;
  color: #409eff;
}

.stat-label {
  font-size: 0.9rem;
  color: #666;
  margin-top: 10px;
}

.action-card {
  background: rgba(255, 255, 255, 0.95);
}

.action-card h3 {
  margin: 0;
  color: #409eff;
}
</style>
