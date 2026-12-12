# OPPO互联占用虚拟网卡修复

安装 OPPO 互联后，如果 Windows 一开 Clash / Mihomo 的 TUN 模式就断网，可以用这个第三方工具指定出口网卡、临时关闭 IPv4 转发，或给 OPPO 的虚拟网卡组件改名。

**[下载最新版 Windows 64 位 EXE](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/oppo-virtual-adapter-repair-windows-amd64.exe)**

适用于 Windows 10 / 11 的 Intel 或 AMD x64 电脑。下载后双击，在 Windows 授权窗口点“是”。需要源码和离线说明，可下载[完整包 ZIP](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/oppo-virtual-adapter-repair-windows-amd64-full.zip)。

## 选哪种修复方式？

三种方式独立使用。查找文件和检测网卡只读，修改与恢复都需要你确认。

| 你的情况 | 选择与操作 |
| --- | --- |
| 使用 Clash Verge Rev 或 Clash for Windows，尤其是还要用 USB 连手机、投屏 | **Clash / Mihomo 配置**。退出代理客户端，选择实际联网的 Wi-Fi 或以太网，确认后重新打开客户端。点“检查是否生效”查看结果。 |
| 网卡选对了，开启 TUN 仍然断网 | **IPv4 转发修复**。点“检测转发状态”，选择正在上网的物理网卡。若显示已开启，可确认后临时关闭。可能影响电脑热点、网络共享和部分虚拟机。 |
| 想通过 OPPO 程序文件排查冲突 | **OPPO DLL 修复**。先登录 OPPO 互联并连接手机，核对工具选中的安装目录，确认改名后重启电脑。USB 连接、投屏或添加新设备可能受影响。 |

**遇到问题可恢复。** 临时关闭转发后，可在 Windows 重启前重新检测，选择同一网卡并确认“恢复原始设置”。配置方式可点“只撤销网卡设置”，保留后来修改的节点和规则。DLL 方式可点“恢复 DLL”并重启。修复或恢复 DLL 时，若目标已存在，确认后会**直接覆盖，不留旧副本**，请核对两个文件名。

[操作与恢复步骤](docs/使用说明.md) · [常见原因](docs/原因说明.md) · [测试结果](TEST_RESULTS.md) · [更新记录](CHANGELOG.md) · [发布页与校验文件](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest)

项目采用 Go 和原生 Win32 开发。[构建与发布说明](docs/发布说明.md) · [MIT 许可证](LICENSE) · [第三方声明](THIRD_PARTY_NOTICES.txt)
