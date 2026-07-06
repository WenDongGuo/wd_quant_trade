# wd_quant_trade

个人量化交易系统。

## 技术栈

- **核心引擎**: Go
- **研究原型**: Python (AkShare)
- **存储**: SQLite → PostgreSQL

## 目录结构

```
├── cmd/              # 可执行程序入口
│   ├── backtest/     # 回测命令行
│   ├── live/         # 实盘入口
│   └── data/         # 数据工具
├── pkg/              # 核心库
│   ├── market/       # 数据模型 (Tick/Bar/Order)
│   ├── feed/         # 行情源接口
│   ├── strategy/     # 策略接口
│   ├── strategies/   # 具体策略实现
│   ├── broker/       # 券商适配器
│   ├── order/        # 订单管理
│   ├── portfolio/    # 持仓管理
│   ├── risk/         # 风控
│   ├── backtest/     # 回测引擎
│   └── store/        # 数据存储
├── python/           # 研究原型
├── data/             # 本地行情数据
└── config/           # 配置文件
```

## 快速开始

```bash
# 编译运行回测
make run-backtest

# 安装 Python 数据依赖
make python-deps

# 拉取沪深300日K数据
python python/data_fetch.py daily 000300 20240101
```

## 策略

| 策略 | 状态 | 说明 |
|------|------|------|
| MA Cross | ✅ Phase 1 | 均线交叉 (5/20) |

## License

MIT
