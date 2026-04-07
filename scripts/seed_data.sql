-- 插入国企央企示例数据
INSERT INTO stocks (code, name, industry, market_cap, controller_type, controller_level, main_business, business_summary, is_military, is_valid) VALUES
-- 石油化工行业
('600028', '中国石化', '石油化工', 6500000000, '国资委', '国务院', '石油勘探开发、炼油化工、油品销售', '中国石化是全球最大的石油化工企业之一，主营业务涵盖油气勘探开发、炼油、化工和销售', false, true),
('601857', '中国石油', '石油天然气', 12500000000, '国资委', '国务院', '油气勘探开发、炼油化工、天然气销售', '中国石油是中国最大的油气生产和供应商，在国内外拥有广泛的油气资产', false, true),

-- 电气设备行业
('600089', '特变电工', '电气设备', 4500000000, '国企', '省级', '变压器、电缆、新能源', '国内最大的变压器生产企业之一，主要产品包括变压器、电缆和新能源装备', false, true),
('600312', '平高电气', '电气设备', 1200000000, '国企', '省级', '高压开关设备', '国内高压开关设备龙头企业，产品主要用于电网建设', false, true),

-- 煤炭行业
('601088', '中国神华', '煤炭', 58000000000, '国资委', '国务院', '煤炭生产、发电、铁路运输', '全球最大的煤炭供应商，拥有完整的煤炭一体化产业链', false, true),
('600508', '上海能源', '煤炭', 1800000000, '国企', '省级', '煤炭开采、洗选、加工', '华东地区重要的煤炭生产企业', false, true),

-- 有色金属行业
('601600', '中国铝业', '有色金属', 8500000000, '国资委', '国务院', '氧化铝、电解铝、铝加工', '全球最大的氧化铝和电解铝生产商之一', false, true),
('600459', '贵研铂业', '有色金属', 800000000, '国企', '省级', '贵金属研发、生产、销售', '国内贵金属行业领先企业', false, true),

-- 军工行业
('600893', '航发动力', '军工', 15000000000, '国资委', '国务院', '航空发动机研制、生产、维修', '国内唯一能够研制、生产军用航空发动机的企业，具有不可替代性', true, true),
('600760', '中航沈飞', '军工', 12000000000, '国资委', '国务院', '航空器制造、维修', '国内重要的军用飞机研制基地', true, true),
('600316', '洪都航空', '军工', 3500000000, '国资委', '国务院', '航空器制造、导弹研制', '国内教练机主要研制基地', true, true),

-- 电力行业
('600795', '国电电力', '电力', 8500000000, '国资委', '国务院', '火力发电、风力发电', '国内最大的电力上市公司之一', false, true),

-- 钢铁行业
('600019', '宝钢股份', '钢铁', 16500000000, '国资委', '国务院', '钢铁冶炼、加工、销售', '国内最大的钢铁联合企业，产品涵盖板材、管材、线材等', false, true),
('000709', '河钢股份', '钢铁', 3200000000, '国企', '省级', '钢铁冶炼、加工', '华北地区最大的钢铁企业之一', false, true),

-- 航运行业
('601866', '中远海发', '航运', 4500000000, '国资委', '国务院', '集装箱航运、租赁', '全球领先的集装箱航运公司', false, true),
('600026', '中远海能', '航运', 3500000000, '国资委', '国务院', '石油及化工运输', '国内最大的油品运输企业', false, true),

-- 建材行业
('600585', '海螺水泥', '建材', 16800000000, '国企', '省级', '水泥、商品熟料', '国内最大的水泥生产企业之一', false, true),
('601668', '中国建筑', '建筑', 24500000000, '国资委', '国务院', '房屋建筑工程、基础设施建设', '全球最大的建筑工程承包商', false, true);

-- 插入股权结构数据
INSERT INTO stock_controller (stock_id, controller_name, controller_type, controller_level, holding_ratio, is_state_owned, remark)
SELECT id, '国务院国有资产监督管理委员会', controller_type, controller_level, 0.5, true, '实际控制人'
FROM stocks WHERE controller_type IN ('国资委', '央企');

-- 插入财务数据（示例）- 中国石化
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2024-09-30', 280000000000, 5800000000, 1500000000000, 780000000000, 0.12, 0.18, 0.02, 0.52 FROM stocks WHERE code = '600028';

INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2023-12-31', 300000000000, 5800000000, 1600000000000, 820000000000, 0.11, 0.17, 0.019, 0.51 FROM stocks WHERE code = '600028';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2022-12-31', 290000000000, 4500000000, 1550000000000, 800000000000, 0.09, 0.16, 0.016, 0.52 FROM stocks WHERE code = '600028';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2021-12-31', 280000000000, 3800000000, 1500000000000, 780000000000, 0.08, 0.15, 0.014, 0.52 FROM stocks WHERE code = '600028';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2020-12-31', 210000000000, 2900000000, 1400000000000, 720000000000, 0.06, 0.14, 0.014, 0.51 FROM stocks WHERE code = '600028';

-- 插入财务数据 - 中国神华
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2024-09-30', 38000000000, 6800000000, 620000000000, 180000000000, 0.15, 0.38, 0.18, 0.29 FROM stocks WHERE code = '601088';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2023-12-31', 35000000000, 6500000000, 620000000000, 180000000000, 0.17, 0.38, 0.19, 0.29 FROM stocks WHERE code = '601088';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2022-12-31', 32000000000, 5800000000, 600000000000, 170000000000, 0.15, 0.36, 0.18, 0.28 FROM stocks WHERE code = '601088';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2021-12-31', 28000000000, 4500000000, 580000000000, 160000000000, 0.12, 0.34, 0.16, 0.28 FROM stocks WHERE code = '601088';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2020-12-31', 22000000000, 3200000000, 550000000000, 150000000000, 0.09, 0.32, 0.15, 0.27 FROM stocks WHERE code = '601088';

-- 插入财务数据 - 海螺水泥
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2024-09-30', 1200000000, 1800000000, 90000000000, 20000000000, 0.18, 0.27, 0.15, 0.22 FROM stocks WHERE code = '600585';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2023-12-31', 1200000000, 1800000000, 90000000000, 20000000000, 0.18, 0.27, 0.15, 0.22 FROM stocks WHERE code = '600585';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2022-12-31', 1100000000, 1600000000, 88000000000, 18000000000, 0.16, 0.26, 0.145, 0.20 FROM stocks WHERE code = '600585';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2021-12-31', 1000000000, 1400000000, 85000000000, 15000000000, 0.14, 0.25, 0.14, 0.18 FROM stocks WHERE code = '600585';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2020-12-31', 850000000, 1000000000, 80000000000, 12000000000, 0.12, 0.24, 0.12, 0.15 FROM stocks WHERE code = '600585';

-- 插入财务数据 - 航发动力(军工)
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2024-09-30', 4200000000, 320000000, 15000000000, 6500000000, 0.08, 0.22, 0.076, 0.43 FROM stocks WHERE code = '600893';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2023-12-31', 4200000000, 320000000, 15000000000, 6500000000, 0.08, 0.22, 0.076, 0.43 FROM stocks WHERE code = '600893';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2022-12-31', 3800000000, 280000000, 14000000000, 6000000000, 0.07, 0.21, 0.074, 0.43 FROM stocks WHERE code = '600893';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2021-12-31', 3500000000, 250000000, 13000000000, 5500000000, 0.065, 0.20, 0.071, 0.42 FROM stocks WHERE code = '600893';
INSERT INTO stock_financials (stock_id, report_date, revenue, profit, total_assets, total_debt, roe, gross_margin, net_margin, debt_ratio)
SELECT id, '2020-12-31', 3200000000, 220000000, 12000000000, 5000000000, 0.06, 0.19, 0.069, 0.42 FROM stocks WHERE code = '600893';

-- 插入行情数据（最近2年）- 中国石化
INSERT INTO stock_price (stock_id, trade_date, open_price, high_price, low_price, close_price, volume, amount, amplitude, change_pct)
SELECT
    id,
    generate_series('2022-10-01'::date, '2024-10-01'::date, '1 day'::interval)::date as trade_date,
    round((4.5 + random() * 0.5)::numeric, 2) as open_price,
    round((4.6 + random() * 0.6)::numeric, 2) as high_price,
    round((4.4 + random() * 0.4)::numeric, 2) as low_price,
    round((4.5 + random() * 0.5)::numeric, 2) as close_price,
    (random() * 50000000)::bigint as volume,
    (random() * 200000000)::numeric as amount,
    round((random() * 5)::numeric, 2) as amplitude,
    round(((random() - 0.5) * 3)::numeric, 2) as change_pct
FROM stocks WHERE code = '600028';

-- 插入行情数据 - 中国神华（周期股低位盘整）
INSERT INTO stock_price (stock_id, trade_date, open_price, high_price, low_price, close_price, volume, amount, amplitude, change_pct)
SELECT
    id,
    generate_series('2022-10-01'::date, '2024-10-01'::date, '1 day'::interval)::date as trade_date,
    round((25 + random() * 2)::numeric, 2) as open_price,
    round((25.5 + random() * 2)::numeric, 2) as high_price,
    round((24.5 + random() * 1.5)::numeric, 2) as low_price,
    round((25 + random() * 1.5)::numeric, 2) as close_price,
    (random() * 30000000)::bigint as volume,
    (random() * 750000000)::numeric as amount,
    round((random() * 4)::numeric, 2) as amplitude,
    round(((random() - 0.5) * 2)::numeric, 2) as change_pct
FROM stocks WHERE code = '601088';

-- 插入行情数据 - 海螺水泥
INSERT INTO stock_price (stock_id, trade_date, open_price, high_price, low_price, close_price, volume, amount, amplitude, change_pct)
SELECT
    id,
    generate_series('2022-10-01'::date, '2024-10-01'::date, '1 day'::interval)::date as trade_date,
    round((24 + random() * 3)::numeric, 2) as open_price,
    round((24.5 + random() * 3.5)::numeric, 2) as high_price,
    round((23.5 + random() * 2.5)::numeric, 2) as low_price,
    round((24 + random() * 3)::numeric, 2) as close_price,
    (random() * 40000000)::bigint as volume,
    (random() * 950000000)::numeric as amount,
    round((random() * 4.5)::numeric, 2) as amplitude,
    round(((random() - 0.5) * 2.5)::numeric, 2) as change_pct
FROM stocks WHERE code = '600585';

-- 插入行情数据 - 航发动力(军工)
INSERT INTO stock_price (stock_id, trade_date, open_price, high_price, low_price, close_price, volume, amount, amplitude, change_pct)
SELECT
    id,
    generate_series('2022-10-01'::date, '2024-10-01'::date, '1 day'::interval)::date as trade_date,
    round((38 + random() * 4)::numeric, 2) as open_price,
    round((38.5 + random() * 4.5)::numeric, 2) as high_price,
    round((37.5 + random() * 3.5)::numeric, 2) as low_price,
    round((38 + random() * 4)::numeric, 2) as close_price,
    (random() * 35000000)::bigint as volume,
    (random() * 1300000000)::numeric as amount,
    round((random() * 5)::numeric, 2) as amplitude,
    round(((random() - 0.5) * 3)::numeric, 2) as change_pct
FROM stocks WHERE code = '600893';

-- 验证数据
SELECT 'stocks' as table_name, COUNT(*) as count FROM stocks
UNION ALL
SELECT 'stock_financials', COUNT(*) FROM stock_financials
UNION ALL
SELECT 'stock_price', COUNT(*) FROM stock_price
UNION ALL
SELECT 'stock_controller', COUNT(*) FROM stock_controller;
