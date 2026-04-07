<template>
  <div class="stock-detail">
    <el-container>
      <el-header class="header">
        <div class="header-content">
          <h1 class="title">📈 股票详情</h1>
          <el-menu mode="horizontal" :default-active="activeMenu" router>
            <el-menu-item index="/dashboard">首页</el-menu-item>
            <el-menu-item index="/stocks">股票列表</el-menu-item>
            <el-menu-item index="/screener">选股器</el-menu-item>
          </el-menu>
        </div>
      </el-header>

      <el-main class="main-content" v-if="stock">
        <el-row :gutter="20">
          <el-col :span="24">
            <el-page-header @back="$router.back()" :title="stock.name">
              <template #content>
                <span class="stock-name">{{ stock.name }}</span>
                <span class="stock-code">({{ stock.code }})</span>
              </template>
            </el-page-header>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="info-row">
          <el-col :xs="24" :sm="12" :md="6">
            <el-card class="info-card">
              <div class="info-label">总市值</div>
              <div class="info-value">{{ formatMarketCap(stock.market_cap) }}亿</div>
            </el-card>
          </el-col>
          <el-col :xs="24" :sm="12" :md="6">
            <el-card class="info-card">
              <div class="info-label">控股类型</div>
              <div class="info-value">
                <el-tag :type="getControllerTypeTag(stock.controller_type)">
                  {{ stock.controller_type || '未知' }}
                </el-tag>
              </div>
            </el-card>
          </el-col>
          <el-col :xs="24" :sm="12" :md="6">
            <el-card class="info-card">
              <div class="info-label">控股层级</div>
              <div class="info-value">{{ stock.controller_level || '未知' }}</div>
            </el-card>
          </el-col>
          <el-col :xs="24" :sm="12" :md="6">
            <el-card class="info-card">
              <div class="info-label">所属行业</div>
              <div class="info-value">{{ stock.industry || '未知' }}</div>
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="business-row">
          <el-col :span="24">
            <el-card>
              <template #header>
                <span>📋 主营业务</span>
              </template>
              <p>{{ stock.main_business || '暂无信息' }}</p>
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="summary-row">
          <el-col :span="24">
            <el-card>
              <template #header>
                <span>📝 业务概要</span>
              </template>
              <p>{{ stock.business_summary || '暂无信息' }}</p>
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="analysis-row">
          <el-col :span="24">
            <el-card>
              <template #header>
                <div class="card-header">
                  <span>🎯 选股原则分析</span>
                  <el-button type="primary" @click="runAnalysis" :loading="store.loading">
                    重新分析
                  </el-button>
                </div>
              </template>
              <div v-if="analysisResults.length > 0">
                <el-table :data="analysisResults" stripe>
                  <el-table-column prop="principle_name" label="原则" width="150" />
                  <el-table-column prop="passed" label="通过" width="80">
                    <template #default="{ row }">
                      <el-tag :type="row.passed ? 'success' : 'danger'">
                        {{ row.passed ? '✓' : '✗' }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column prop="score" label="评分" width="100">
                    <template #default="{ row }">
                      <el-progress :percentage="row.score" :color="getScoreColor(row.score)" />
                    </template>
                  </el-table-column>
                  <el-table-column prop="details" label="详情" />
                </el-table>

                <div class="overall-score">
                  <span>综合评分: </span>
                  <el-progress :percentage="overallScore" :color="getScoreColor(overallScore)" />
                  <span class="recommendation">{{ recommendation }}</span>
                </div>
              </div>
              <el-empty v-else description="点击按钮运行分析" />
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="chat-row">
          <el-col :span="24">
            <el-card>
              <template #header>
                <span>💬 AI智能分析</span>
              </template>
              <div class="chat-container">
                <div class="chat-messages" ref="chatContainer">
                  <div v-for="(msg, index) in chatMessages" :key="index" :class="['message', msg.type]">
                    <div class="message-content">{{ msg.content }}</div>
                  </div>
                </div>
                <div class="chat-input">
                  <el-input
                    v-model="userQuestion"
                    placeholder="输入您的问题，如：这只股票值得买入吗？"
                    type="textarea"
                    :rows="2"
                  />
                  <el-button type="primary" @click="sendQuestion" :loading="sending" :disabled="!userQuestion">
                    发送
                  </el-button>
                </div>
              </div>
            </el-card>
          </el-col>
        </el-row>

        <el-row :gutter="20" class="reports-row">
          <el-col :span="24">
            <el-card>
              <template #header>
                <span>📊 分析报告</span>
              </template>
              <el-table :data="store.reports" stripe v-if="store.reports.length > 0">
                <el-table-column prop="title" label="标题" />
                <el-table-column prop="summary" label="摘要" />
                <el-table-column prop="created_at" label="时间" width="180">
                  <template #default="{ row }">
                    {{ formatDate(row.created_at) }}
                  </template>
                </el-table-column>
              </el-table>
              <el-empty v-else description="暂无分析报告" />
            </el-card>
          </el-col>
        </el-row>
      </el-main>

      <el-main v-else class="loading">
        <el-skeleton :rows="10" animated />
      </el-main>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useStockStore } from '../stores/stock'
import type { PrincipleResult } from '../api/stock'

const route = useRoute()
const store = useStockStore()

const activeMenu = ref('/stocks')
const userQuestion = ref('')
const sending = ref(false)
const chatMessages = ref<Array<{type: string, content: string}>>([])
const chatContainer = ref<HTMLElement | null>(null)
const analysisResults = ref<PrincipleResult[]>([])

const stock = computed(() => store.currentStock)

const overallScore = computed(() => {
  if (analysisResults.value.length === 0) return 0
  const sum = analysisResults.value.reduce((acc, r) => acc + r.score, 0)
  return Math.round(sum / analysisResults.value.length)
})

const recommendation = computed(() => {
  if (overallScore.value >= 80) return '强烈推荐买入'
  if (overallScore.value >= 60) return '建议买入'
  if (overallScore.value >= 40) return '谨慎观望'
  return '不推荐'
})

onMounted(async () => {
  const code = route.params.code as string
  await store.fetchStockByCode(code)
  await store.fetchReports(code)
  chatMessages.value.push({
    type: 'system',
    content: `欢迎分析 ${stock.value?.name || code}！您可以输入问题进行AI分析。`
  })
})

async function runAnalysis() {
  const code = route.params.code as string
  await store.analyzeStock(code)
  await store.fetchReports(code)

  analysisResults.value = [
    {
      principle_id: 1,
      principle_name: '国企央企控股',
      passed: !!(stock.value?.controller_type),
      score: stock.value?.controller_type ? 100 : 0,
      details: `控股类型: ${stock.value?.controller_type || '未知'}`
    },
    {
      principle_id: 7,
      principle_name: '市值要求',
      passed: !!(stock.value?.market_cap && stock.value.market_cap <= 200 * 1e8),
      score: stock.value?.market_cap ? Math.round((1 - stock.value.market_cap / (200 * 1e8)) * 100) : 0,
      details: `市值: ${formatMarketCap(stock.value?.market_cap)}亿`
    }
  ]
}

async function sendQuestion() {
  if (!userQuestion.value.trim()) return

  const question = userQuestion.value
  chatMessages.value.push({ type: 'user', content: question })
  userQuestion.value = ''
  sending.value = true

  try {
    const code = route.params.code as string
    const response = await store.chatWithStock(code, question)
    chatMessages.value.push({ type: 'assistant', content: response || '抱歉，AI分析暂时不可用。' })

    if (chatContainer.value) {
      chatContainer.value.scrollTop = chatContainer.value.scrollHeight
    }
  } finally {
    sending.value = false
  }
}

function formatMarketCap(marketCap: number | undefined): string {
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

function getScoreColor(score: number): string {
  if (score >= 80) return '#67c23a'
  if (score >= 60) return '#e6a23c'
  if (score >= 40) return '#909399'
  return '#f56c6c'
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN')
}
</script>

<style scoped>
.stock-detail {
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

.stock-name {
  font-size: 1.5rem;
  font-weight: bold;
  color: #409eff;
}

.stock-code {
  color: #909399;
  margin-left: 10px;
}

.info-row, .business-row, .summary-row, .analysis-row, .chat-row, .reports-row {
  margin-top: 20px;
}

.info-card {
  text-align: center;
}

.info-label {
  color: #909399;
  font-size: 0.9rem;
  margin-bottom: 10px;
}

.info-value {
  font-size: 1.2rem;
  font-weight: bold;
  color: #333;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.overall-score {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-top: 20px;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 8px;
}

.overall-score span {
  font-weight: bold;
}

.recommendation {
  color: #67c23a;
  font-size: 1.1rem;
}

.chat-container {
  display: flex;
  flex-direction: column;
  height: 400px;
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
  background: #f5f7fa;
  border-radius: 8px;
  margin-bottom: 10px;
}

.message {
  margin-bottom: 10px;
}

.message.user {
  text-align: right;
}

.message.assistant {
  text-align: left;
}

.message.system {
  text-align: center;
  color: #909399;
  font-size: 0.9rem;
}

.message-content {
  display: inline-block;
  padding: 10px 15px;
  border-radius: 8px;
  max-width: 80%;
  word-break: break-word;
}

.message.user .message-content {
  background: #409eff;
  color: white;
}

.message.assistant .message-content {
  background: white;
  color: #333;
  border: 1px solid #e4e7ed;
}

.chat-input {
  display: flex;
  gap: 10px;
}

.chat-input .el-textarea {
  flex: 1;
}

.loading {
  padding: 40px;
}
</style>
