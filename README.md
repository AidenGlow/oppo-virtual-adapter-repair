# OPPO 互联占用虚拟网卡修复

装了 OPPO 互联，Windows 一开 Clash / Mihomo 的 TUN 模式就断网？这个第三方工具可以帮你排查虚拟网卡冲突，并提供三种可选的修复方式。

**[下载最新版 Windows 64 位 EXE](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/oppo-virtual-adapter-repair-windows-amd64.exe)** · [完整包](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/oppo-virtual-adapter-repair-windows-amd64-full.zip) · [SHA256 校验](https://github.com/AidenGlow/oppo-virtual-adapter-repair/releases/latest/download/SHA256-latest.txt) · [项目网站](https://aidenglow.github.io/oppo-virtual-adapter-repair/)

Windows 10 / 11 的 Intel 或 AMD x64 电脑直接下载 EXE，双击后按系统提示授权，无需安装。

**v1.14.1** 支持浅色和深色界面，修复了在不同缩放比例的屏幕之间拖动窗口时可能发生的闪退。点击标题栏的月亮或太阳图标即可切换外观。

[![v1.14.1 浅色首页，三种修复方式均可独立选择](docs/images/home-light.png)](docs/使用说明.md#界面预览)

[查看深色界面和操作截图](docs/使用说明.md#界面预览)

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
