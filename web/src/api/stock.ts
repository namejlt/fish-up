import axios from 'axios'

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

apiClient.interceptors.response.use(
  response => response.data,
  error => {
    console.error('API Error:', error)
    return Promise.reject(error)
  }
)

export interface Stock {
  id: number
  code: string
  name: string
  industry: string | null
  market_cap: number
  controller_type: string
  controller_level: string
  main_business: string
  business_summary: string
  is_military: boolean
  is_valid: boolean
}

export interface StockFinancial {
  id: number
  stock_id: number
  report_date: string
  revenue: number
  profit: number
  total_assets: number
  total_debt: number
  roe: number
  gross_margin: number
  net_margin: number
}

export interface StockPrice {
  id: number
  stock_id: number
  trade_date: string
  open_price: number
  high_price: number
  low_price: number
  close_price: number
  volume: number
  amount: number
}

export interface Report {
  id: number
  stock_id: number
  title: string
  content: string
  summary: string
  report_type: string
  principles: any
  score: any
  created_at: string
}

export interface Principle {
  id: number
  name: string
  weight: number
  summary: string
}

export interface AnalysisResult {
  stock: Stock
  principles: PrincipleResult[]
  overall_score: number
  recommendation: string
  risk_factors: string[]
}

export interface PrincipleResult {
  principle_id: number
  principle_name: string
  passed: boolean
  score: number
  details: string
}

export interface ScreenerCriteria {
  controller_types?: string[]
  controller_levels?: string[]
  min_market_cap?: number
  max_market_cap?: number
  industries?: string[]
  is_military?: boolean
}

export const stockApi = {
  getStocks(page: number = 1, pageSize: number = 20) {
    return apiClient.get('/stocks', { params: { page, page_size: pageSize } })
  },

  getStockByCode(code: string) {
    return apiClient.get(`/stocks/${code}`)
  },

  getStockFinancials(code: string, years: number = 4) {
    return apiClient.get(`/stocks/${code}/financials`, { params: { years } })
  },

  getStockPrices(code: string, days: number = 365) {
    return apiClient.get(`/stocks/${code}/prices`, { params: { days } })
  },

  getStockReports(code: string) {
    return apiClient.get(`/stocks/${code}/reports`)
  }
}

export const screenerApi = {
  screenStocks(criteria: ScreenerCriteria) {
    return apiClient.get('/screener', { params: criteria })
  },

  getPrinciples() {
    return apiClient.get('/screener/principles')
  }
}

export const reportApi = {
  createReport(stockCode: string) {
    return apiClient.post('/reports', { stock_code: stockCode })
  }
}

export const chatApi = {
  chat(stockCode: string, userQuestion: string) {
    return apiClient.post('/chat', {
      stock_code: stockCode,
      user_question: userQuestion
    })
  }
}

export const modelApi = {
  getAvailableModels() {
    return apiClient.get('/models')
  },

  switchModel(model: string) {
    return apiClient.post('/models/switch', { model })
  }
}

export default apiClient
