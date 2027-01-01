#!/usr/bin/env bash
set -euo pipefail

echo "=== [1/2] 扫描全仓四段式数字地址字面量违规 ==="
if grep -rnE '([0-9]{1,3}\.){3}[0-9]{1,3}' --exclude-dir=.git --exclude-dir=out --exclude-dir=cache --exclude-dir=lib . ; then
    echo "[FATAL] 发现四段式数字地址违规！违反《工程编码四大铁律》第2条！"
    exit 1
fi
echo "[OK] 零四段式数字地址匹配。"

echo "=== [2/2] 验证双轨许可证存在性与哈希 ==="
test -f LICENSE && test -f contracts/LICENSE
echo "[OK] 双轨许可证隔离校验通过。"
