<template>
  <div class="stock-list">
    <el-container>
      <el-header class="header">
        <div class="header-content">
          <h1 class="title">📊 股票列表</h1>
          <el-menu mode="horizontal" :default-active="activeMenu" router>
            <el-menu-item index="/dashboard">首页</el-menu-item>
            <el-menu-item index="/stocks">股票列表</el-menu-item>
            <el-menu-item index="/screener">选股器</el-menu-item>
          </el-menu>
        </div>
      </el-header>

      <el-main class="main-content">
        <el-card class="filter-card">
          <el-form :inline="true" :model="filters">
            <el-form-item label="股票代码">
              <el-input v-model="filters.code" placeholder="如: 600028" clearable />
            </el-form-item>
            <el-form-item label="控股类型">
              <el-select v-model="filters.controllerType" placeholder="全部" clearable>
                <el-option label="国资委" value="国资委" />
                <el-option label="央企" value="央企" />
                <el-option label="国企" value="国企" />
              </el-select>
            </el-form-item>
            <el-form-item label="控股层级">
              <el-select v-model="filters.controllerLevel" placeholder="全部" clearable>
                <el-option label="国务院" value="国务院" />
                <el-option label="省级" value="省级" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleSearch">查询</el-button>
              <el-button @click="resetFilters">重置</el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <el-card class="table-card">
          <el-table :data="displayedStocks" v-loading="store.loading" stripe>
            <el-table-column prop="code" label="股票代码" width="120" fixed>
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
            <el-table-column prop="mainBusiness" label="主营业务" min-width="200">
              <template #default="{ row }">
                {{ row.main_business || '-' }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" size="small" @click="$router.push(`/stock/${row.code}`)">
                  查看详情
                </el-button>
              </template>
            </el-table-column>
          </el-table>

          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :total="store.total"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handlePageChange"
            class="pagination"
          />
        </el-card>
      </el-main>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useStockStore } from '../stores/stock'
import type { Stock } from '../api/stock'

const store = useStockStore()
const activeMenu = ref('/stocks')
const currentPage = ref(1)
const pageSize = ref(20)

const filters = ref({
  code: '',
  controllerType: '',
  controllerLevel: ''
})

onMounted(async () => {
  await store.fetchStocks(currentPage.value, pageSize.value)
})

const displayedStocks = computed(() => {
  let stocks = store.stocks

  if (filters.value.code) {
    stocks = stocks.filter(s => s.code.includes(filters.value.code))
  }
  if (filters.value.controllerType) {
    stocks = stocks.filter(s => s.controller_type === filters.value.controllerType)
  }
  if (filters.value.controllerLevel) {
    stocks = stocks.filter(s => s.controller_level === filters.value.controllerLevel)
  }

  return stocks
})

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

function handleSearch() {
  currentPage.value = 1
  store.fetchStocks(currentPage.value, pageSize.value)
}

function resetFilters() {
  filters.value = {
    code: '',
    controllerType: '',
    controllerLevel: ''
  }
  handleSearch()
}

function handleSizeChange(newSize: number) {
  pageSize.value = newSize
  store.fetchStocks(currentPage.value, newSize)
}

function handlePageChange(newPage: number) {
  currentPage.value = newPage
  store.fetchStocks(newPage, pageSize.value)
}
</script>

<style scoped>
.stock-list {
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

.filter-card {
  margin-bottom: 20px;
}

.table-card {
  background: white;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
