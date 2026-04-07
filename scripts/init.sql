-- Stock Analyzer Database Schema
-- PostgreSQL 15+

-- 股票基础信息表
CREATE TABLE IF NOT EXISTS stocks (
    id SERIAL PRIMARY KEY,
    code VARCHAR(10) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    industry VARCHAR(100),
    market_cap DECIMAL(20,2),
    controller_type VARCHAR(20),
    controller_level VARCHAR(20),
    business_summary TEXT,
    main_business TEXT,
    listed_date DATE,
    is_military BOOLEAN DEFAULT FALSE,
    is_valid BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 财务数据表
CREATE TABLE IF NOT EXISTS stock_financials (
    id SERIAL PRIMARY KEY,
    stock_id INTEGER REFERENCES stocks(id) ON DELETE CASCADE,
    report_date DATE NOT NULL,
    revenue DECIMAL(20,2),
    profit DECIMAL(20,2),
    total_assets DECIMAL(20,2),
    total_debt DECIMAL(20,2),
    roe DECIMAL(10,4),
    gross_margin DECIMAL(10,4),
    net_margin DECIMAL(10,4),
    debt_ratio DECIMAL(10,4),
    current_ratio DECIMAL(10,4),
    quick_ratio DECIMAL(10,4),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 行情数据表
CREATE TABLE IF NOT EXISTS stock_price (
    id SERIAL PRIMARY KEY,
    stock_id INTEGER REFERENCES stocks(id) ON DELETE CASCADE,
    trade_date DATE NOT NULL,
    open_price DECIMAL(10,2),
    high_price DECIMAL(10,2),
    low_price DECIMAL(10,2),
    close_price DECIMAL(10,2),
    volume BIGINT,
    amount DECIMAL(20,2),
    amplitude DECIMAL(10,4),
    change_pct DECIMAL(10,4),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 实际控制人/股权结构表
CREATE TABLE IF NOT EXISTS stock_controller (
    id SERIAL PRIMARY KEY,
    stock_id INTEGER REFERENCES stocks(id) ON DELETE CASCADE,
    controller_name VARCHAR(200),
    controller_type VARCHAR(50),
    controller_level VARCHAR(20),
    holding_ratio DECIMAL(10,4),
    is_state_owned BOOLEAN DEFAULT FALSE,
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 分析报告表
CREATE TABLE IF NOT EXISTS reports (
    id SERIAL PRIMARY KEY,
    stock_id INTEGER REFERENCES stocks(id) ON DELETE CASCADE,
    title VARCHAR(200),
    content TEXT,
    summary TEXT,
    report_type VARCHAR(50),
    principles JSONB,
    score JSONB,
    tags TEXT[],
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 用户查询记录表
CREATE TABLE IF NOT EXISTS user_queries (
    id SERIAL PRIMARY KEY,
    stock_id INTEGER REFERENCES stocks(id) ON DELETE CASCADE,
    query_text TEXT,
    response_text TEXT,
    model_used VARCHAR(50),
    tokens_used INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 系统配置表
CREATE TABLE IF NOT EXISTS system_config (
    id SERIAL PRIMARY KEY,
    config_key VARCHAR(100) UNIQUE NOT NULL,
    config_value TEXT,
    description VARCHAR(200),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 数据源记录表
CREATE TABLE IF NOT EXISTS data_source_log (
    id SERIAL PRIMARY KEY,
    source_type VARCHAR(50),
    stock_code VARCHAR(10),
    data_type VARCHAR(50),
    status VARCHAR(20),
    message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_stocks_code ON stocks(code);
CREATE INDEX IF NOT EXISTS idx_stocks_industry ON stocks(industry);
CREATE INDEX IF NOT EXISTS idx_stocks_market_cap ON stocks(market_cap);
CREATE INDEX IF NOT EXISTS idx_stocks_controller ON stocks(controller_type, controller_level);
CREATE INDEX IF NOT EXISTS idx_financials_stock_date ON stock_financials(stock_id, report_date);
CREATE INDEX IF NOT EXISTS idx_price_stock_date ON stock_price(stock_id, trade_date);
CREATE INDEX IF NOT EXISTS idx_reports_stock ON reports(stock_id);
CREATE INDEX IF NOT EXISTS idx_queries_stock ON user_queries(stock_id);
