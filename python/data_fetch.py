# Python 数据工具链
# 用于从 AkShare/Tushare 获取 A股行情数据，导出为 CSV 供 Go 引擎使用

import os
import sys
import csv
from pathlib import Path

# 项目根目录
ROOT = Path(__file__).resolve().parent.parent

def fetch_daily(symbol, start_date="20200101", end_date=None):
    """
    获取日K线数据并保存为CSV。
    依赖: pip install akshare

    用法:
        from python.data_fetch import fetch_daily
        fetch_daily("000300", start_date="20240101")
    """
    try:
        import akshare as ak
    except ImportError:
        print("请先安装 akshare: pip install akshare")
        sys.exit(1)

    df = ak.stock_zh_index_daily(symbol=symbol)
    # 过滤日期范围
    if start_date:
        df = df[df['date'] >= start_date]
    if end_date:
        df = df[df['date'] <= end_date]

    # 保存
    out_dir = ROOT / "data" / "daily"
    out_dir.mkdir(parents=True, exist_ok=True)
    out_path = out_dir / f"{symbol}_daily.csv"
    df.to_csv(out_path, index=False)
    print(f"已保存 {len(df)} 条日K数据到 {out_path}")
    return df


def fetch_60min(symbol, start_date="20240101"):
    """
    获取60分钟K线数据。
    依赖: pip install akshare
    """
    try:
        import akshare as ak
    except ImportError:
        print("请先安装 akshare: pip install akshare")
        sys.exit(1)

    df = ak.stock_zh_index_daily(symbol=symbol)
    # 保存
    out_dir = ROOT / "data" / "minute"
    out_dir.mkdir(parents=True, exist_ok=True)
    out_path = out_dir / f"{symbol}_60min.csv"
    df.to_csv(out_path, index=False)
    print(f"已保存 {len(df)} 条数据到 {out_path}")
    return df


def list_symbols():
    """列出可用的指数和股票列表"""
    try:
        import akshare as ak
        df = ak.stock_zh_index_spot_em()
        print("可用的指数:")
        print(df[['index_code', 'index_name']].to_string())
        return df
    except ImportError:
        print("请先安装 akshare")
        return None


if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("用法:")
        print("  python data_fetch.py daily <symbol> [start_date]")
        print("  python data_fetch.py list")
        print("示例:")
        print("  python data_fetch.py daily 000300 20240101  # 沪深300日K")
        sys.exit(1)

    cmd = sys.argv[1]
    if cmd == "daily":
        symbol = sys.argv[2] if len(sys.argv) > 2 else "000300"
        start = sys.argv[3] if len(sys.argv) > 3 else "20200101"
        end = sys.argv[4] if len(sys.argv) > 4 else None
        fetch_daily(symbol, start, end)
    elif cmd == "list":
        list_symbols()
    else:
        print(f"未知命令: {cmd}")
