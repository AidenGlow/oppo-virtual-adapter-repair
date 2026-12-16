# <img src="docs/images/app.png" width="40" height="40" alt=""> OPPO 互联 TUN 断网修复工具

安装 OPPO 互联后，**Clash / Mihomo 一开 TUN 就断网，关掉就能上网**？这个 Windows 工具可以帮你排查网卡冲突。

**[下载最新版 Windows 64 位 EXE](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/oppo-virtual-adapter-repair-windows-amd64.exe)** · [完整包](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/oppo-virtual-adapter-repair-windows-amd64-full.zip) · [SHA256 校验](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/SHA256-latest.txt) · [项目网站](https://aidenglow.github.io/oppo-virtual-adapter-repair/)

适用于 Windows 10 / 11 x64（Intel 或 AMD）。双击 EXE，按提示同意以管理员身份运行，无需安装。

## 我该选哪种修复方式？

| 遇到的情况 | 在工具里选 | 具体操作 |
| --- | --- | --- |
| 不确定从哪开始，或需要 USB 连接、投屏 | **Clash / Mihomo 配置** | 退出客户端，为 TUN 指定正在上网的 Wi-Fi 或以太网。无需改动 OPPO 文件。 |
| 确认网卡选对了，仍然断网 | **IPv4 转发修复** | 检测转发状态。若已开启，可临时关闭再测试。关闭后可能影响热点、网络共享和虚拟机。 |
| 怀疑 OPPO 虚拟网卡组件冲突 | **OPPO DLL 修复** | 给 OPPO 安装目录里的 `wintun.dll` 改名并重启电脑。可能影响 USB 连接、投屏和新设备配对。 |

三种方式独立使用，选一种即可。打开工具、查找文件和检测网卡都不会修改设置。修改和恢复前会请你确认。

**怎样确认能上网？** 指定网卡后，重新打开 Clash Verge Rev 或 Clash for Windows 并开启 TUN。点「检查是否生效」核对网卡，再打开网页测试能否上网。

## 需要撤销时

- **网卡配置**　退出客户端。点「只撤销网卡设置」可保留后来修改的节点和规则。点「恢复 YAML 备份」会还原整份配置。
- **IPv4 转发**　在重启 Windows 前重新检测，选中同一张网卡，点「恢复原始设置」。退出工具不会自动恢复。
- **OPPO DLL**　保留改名后的文件。点「恢复 DLL」后重启电脑。修复或恢复时，若目标文件已存在，确认覆盖后不会保留旧副本。

[查看详细操作和恢复步骤](docs/使用说明.md) · [了解断网原因](docs/原因说明.md) · [反馈问题](https://github.com/AidenGlow/oppo-virtual-adapter-repair/issues)

## 界面预览

[![v1.14.2 首页，可独立选择三种修复方式](docs/images/home-light.png)](docs/使用说明.md#界面预览)

[查看深色界面、网卡选择和各项操作截图](docs/使用说明.md#界面预览)

这是第三方开源工具，与 OPPO 官方无关。请认准右下角带扳手和网线插头的图标。

[构建与发布](docs/发布说明.md) · [测试结果](TEST_RESULTS.md) · [更新记录](CHANGELOG.md) · [MIT 许可证](LICENSE) · [第三方声明](THIRD_PARTY_NOTICES.txt)
