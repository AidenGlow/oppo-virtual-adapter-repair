# 测试结果与已知范围

## v1.12.0（2026-12-05）

Windows 64 位全量回归通过 89 项顶层测试、31 个模糊测试种子，0 失败。1 项符号链接测试因权限不足跳过。go vet 和 Windows GUI 构建通过。另用实际 IPv4 接口核对只读查询结果，缺失的网卡显示无法确认，Windows Shell 成功提取大、小图标。临时 DLL 验证了修复与恢复两个覆盖方向及取消操作。本轮未使用真实手机验证 USB 或重启后的联网效果。

[构建记录](verification/v1.12.0/build.json) · [历次版本测试记录](https://github.com/AidenGlow/oppo-virtual-adapter-repair/blob/v1.12.0/TEST_RESULTS.md)
