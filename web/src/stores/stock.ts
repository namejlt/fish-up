import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Stock, StockFinancial, StockPrice, Report, PrincipleResult, AnalysisResult } from '../api/stock'
import { stockApi, screenerApi, reportApi, chatApi } from '../api/stock'

export const useStockStore = defineStore('stock', () => {
  const stocks = ref<Stock[]>([])
  const currentStock = ref<Stock | null>(null)
  const financials = ref<StockFinancial[]>([])
  const prices = ref<StockPrice[]>([])
  const reports = ref<Report[]>([])
  const analysisResult = ref<AnalysisResult | null>(null)
  const principles = ref<any[]>([])
  const chatResponse = ref('')
  const loading = ref(false)
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(20)

  async function fetchStocks(p = 1, ps = 20) {
    loading.value = true
    try {
      const res: any = await stockApi.getStocks(p, ps)
      stocks.value = res.stocks || []
      total.value = res.total || 0
      page.value = res.page || 1
      pageSize.value = res.page_size || 20
    } finally {
      loading.value = false
    }
  }

  async function fetchStockByCode(code: string) {
    loading.value = true
    try {
      currentStock.value = await stockApi.getStockByCode(code)
    } finally {
      loading.value = false
    }
  }

  async function fetchFinancials(code: string, years: number = 4) {
    const res: any = await stockApi.getStockFinancials(code, years)
    financials.value = res.financials || []
  }

  async function fetchPrices(code: string, days: number = 365) {
    const res: any = await stockApi.getStockPrices(code, days)
    prices.value = res.prices || []
  }

  async function fetchReports(code: string) {
    const res: any = await stockApi.getStockReports(code)
    reports.value = res.reports || []
  }

  async function fetchPrinciples() {
    const res: any = await screenerApi.getPrinciples()
    principles.value = res.principles || []
  }

  async function analyzeStock(code: string) {
    loading.value = true
    try {
      const res: any = await reportApi.createReport(code)
      reports.value.unshift(res)
      return res
    } finally {
      loading.value = false
    }
  }

  async function chatWithStock(code: string, question: string) {
    loading.value = true
    try {
      const res: any = await chatApi.chat(code, question)
      chatResponse.value = res.response || ''
      return res.response
    } finally {
      loading.value = false
    }
  }

  return {
    stocks,
    currentStock,
    financials,
    prices,
    reports,
    analysisResult,
    principles,
    chatResponse,
    loading,
    total,
    page,
    pageSize,
    fetchStocks,
    fetchStockByCode,
    fetchFinancials,
    fetchPrices,
    fetchReports,
    fetchPrinciples,
    analyzeStock,
    chatWithStock
  }
})
