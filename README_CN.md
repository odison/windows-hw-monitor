# Windows 硬件温度监控工具

[English](README.md) | 简体中文

一个使用 Go 开发的 Windows 系统托盘硬件温度监控工具，通过温度计图标实时显示硬件温度。

## ✨ 功能特性

- 🌡️ **动态温度计图标**：根据温度自动变色的温度计图标
  - 绿色：< 65°C（正常）
  - 黄色：65-74°C（警告）
  - 橙色：75-84°C（较高）
  - 红色：≥ 85°C（危险）
  - 灰色：0°C（获取失败）

- 📊 **全面硬件监控**
  - CPU 温度（自动检测所有核心，取最大值）
  - GPU 温度（支持 NVIDIA/AMD，取最大值）
  - 硬盘温度（支持 HDD/SSD/NVMe，取最大值）

- 🎯 **智能显示**
  - 图标显示所有硬件中的最高温度
  - 鼠标悬停显示详细温度数据
  - 每 5 秒自动刷新
  - 右键菜单支持手动刷新和退出

- ⚡ **高性能运行**
  - 完全静默运行，无窗口闪烁
  - CPU 使用率 < 1%
  - 内存占用 < 20MB
  - 不影响日常办公和游戏

## 📋 系统要求

- Windows 7/8/10/11（64位）
- **LibreHardwareMonitor**（必须安装）
- Go 1.21 或更高版本（仅开发需要）

## 🚀 快速开始

### 第一步：安装 LibreHardwareMonitor（必须）

**LibreHardwareMonitor 是温度数据的来源，必须先安装并运行！**

1. **下载 LibreHardwareMonitor**
   ```
   官方下载地址：https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases/latest
   ```
   - 下载最新版本的 ZIP 文件（例如：`LibreHardwareMonitor-net472.zip`）
   - 解压到任意目录（建议：`C:\Program Files\LibreHardwareMonitor\`）

2. **以管理员权限运行 LibreHardwareMonitor**
   
   **⚠️ 重要：必须以管理员权限运行，否则无法读取硬件传感器！**
   
   - 右键点击 `LibreHardwareMonitor.exe`
   - 选择 **"以管理员身份运行"**
   - 首次运行会弹出用户账户控制（UAC）提示，点击"是"

3. **验证 LibreHardwareMonitor 正在运行**
   
   - 系统托盘（右下角）会出现 LibreHardwareMonitor 图标
   - 可以看到 CPU、GPU、主板等硬件的温度数据
   - **保持 LibreHardwareMonitor 在后台运行**

4. **（可选）设置开机自启动**
   
   为了方便使用，可以让 LibreHardwareMonitor 开机自动启动：
   - 在 LibreHardwareMonitor 中：`选项` → `随 Windows 启动时运行`
   - 或者将快捷方式添加到启动文件夹：
     ```
     Windows + R → 输入 shell:startup → 粘贴 LibreHardwareMonitor 快捷方式
     ```

### 第二步：下载并运行温度监控工具

1. **下载最新版本**
   ```
   从 Releases 页面下载 hw-monitor.exe
   ```

2. **运行程序**
   ```powershell
   # 方法1：直接双击运行
   双击 hw-monitor.exe

   # 方法2：命令行运行
   .\hw-monitor.exe
   ```

3. **查看温度信息**
   
   - 系统托盘会显示**彩色温度计图标**
   - 图标颜色自动根据最高温度变化
   - 鼠标悬停查看详细信息：
     ```
     CPU: 69°C
     GPU: 67°C
     硬盘: 49°C
     ```
   - 右键图标可以：
     - 🔄 手动刷新温度
     - ❌ 退出程序

### 第三步：验证是否正常工作

1. **检查图标颜色**
   - 如果显示**彩色温度计**（绿/黄/橙/红）→ 正常工作 ✅
   - 如果显示**灰色温度计** → LibreHardwareMonitor 未运行或无数据 ❌

2. **查看日志文件**（可选）
   ```powershell
   # 查看最新日志
   Get-Content hw-monitor.log -Encoding UTF8 -Tail 20
   ```
   
   正常运行的日志示例：
   ```
   📊 通过 PowerShell 找到 56 个温度传感器
   ✓ CPU: 69.0°C (51 个传感器，取最大值)
   ✓ GPU: 67.1°C (2 个传感器，取最大值)
   ✓ 硬盘: 49.0°C (3 个传感器，取最大值)
   ✅ 成功从 LibreHardwareMonitor (PowerShell) 获取温度
   🌡️ 生成温度计图标: 黄色液柱 (CPU:69°C GPU:67°C 硬盘:49°C 最高:69°C)
   ```

## ❓ 常见问题

### Q1: 图标显示为灰色，温度为 0°C？

**A:** 这表示无法获取温度数据，请检查：

1. ✅ LibreHardwareMonitor 是否正在运行？
   ```powershell
   # 检查进程
   Get-Process LibreHardwareMonitor -ErrorAction SilentlyContinue
   ```

2. ✅ LibreHardwareMonitor 是否以管理员权限运行？
   - 必须右键 → "以管理员身份运行"

3. ✅ 查看日志文件了解详细错误
   ```powershell
   Get-Content hw-monitor.log -Encoding UTF8 -Tail 30
   ```

### Q2: 温度数据不准确？

**A:** 程序使用以下策略获取温度：

- **CPU 温度**：所有 CPU 核心传感器的**最大值**（最热的核心）
- **GPU 温度**：所有 GPU 传感器的**最大值**
- **硬盘温度**：所有硬盘传感器的**最大值**
- **图标显示**：CPU/GPU/硬盘三者中的**最高温度**

这种策略确保不会遗漏任何过热的硬件。

### Q3: 程序启动后看不到图标？

**A:** 可能需要：

1. 检查系统托盘溢出区域（点击任务栏的 `^` 图标）
2. 重启 Windows 资源管理器：
   ```powershell
   Stop-Process -Name explorer -Force
   # Explorer 会自动重启
   ```

### Q4: 想要开机自动启动？

**A:** 两种方法：

**方法1：启动文件夹**
```powershell
# 打开启动文件夹
explorer shell:startup

# 将 hw-monitor.exe 快捷方式复制到此文件夹
```

**方法2：任务计划程序**
1. 打开"任务计划程序"（Win + R → `taskschd.msc`）
2. 创建基本任务
3. 触发器：登录时
4. 操作：启动程序 → 选择 `hw-monitor.exe`

### Q5: 如何卸载？

**A:** 

1. 右键系统托盘图标 → 退出
2. 删除 `hw-monitor.exe` 文件
3. （可选）删除 `hw-monitor.log` 日志文件
4. 如果不再需要 LibreHardwareMonitor，也可以卸载它

### Q6: 为什么必须要 LibreHardwareMonitor？

**A:** 

Windows 系统本身不提供标准的硬件温度接口。LibreHardwareMonitor 是一个成熟的开源硬件监控工具，它：

- ✅ 支持各种 CPU（Intel、AMD）
- ✅ 支持各种 GPU（NVIDIA、AMD、Intel）
- ✅ 支持硬盘、主板、内存等
- ✅ 提供 WMI 接口供其他程序调用
- ✅ 完全免费开源

本程序通过 PowerShell 静默调用 LibreHardwareMonitor 的 WMI 接口获取数据。

## 🔧 开发者指南

### 编译环境准备

1. **安装 Go**
   ```
   下载地址：https://go.dev/dl/
   推荐版本：Go 1.21+
   ```

2. **克隆项目**
   ```powershell
   git clone https://github.com/yourusername/windows-hw-monitor.git
   cd windows-hw-monitor
   ```

3. **安装依赖**
   ```powershell
   go mod download
   ```

### 编译运行

```powershell
# 开发模式运行（带控制台窗口）
go run .

# 编译为可执行文件
go build -o hw-monitor.exe

# 编译无控制台窗口版本（推荐）
go build -ldflags="-H windowsgui" -o hw-monitor.exe
```

### 技术架构

```
┌─────────────────────────────────────────────────────────┐
│                    hw-monitor.exe                        │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌──────────────┐     ┌──────────────┐                 │
│  │   systray    │────▶│  温度计图标   │                 │
│  │  系统托盘     │     │  动态生成     │                 │
│  └──────────────┘     └──────────────┘                 │
│         │                                                │
│         ▼                                                │
│  ┌──────────────────────────────────┐                  │
│  │     温度数据获取模块              │                  │
│  │  (temperature.go)                │                  │
│  └──────────────────────────────────┘                  │
│         │                                                │
│         ▼                                                │
│  ┌──────────────────────────────────┐                  │
│  │   PowerShell 桥接                │                  │
│  │   (隐藏执行窗口)                  │                  │
│  └──────────────────────────────────┘                  │
└─────────────────────────────────────────────────────────┘
                    │
                    ▼ WMI 查询
┌─────────────────────────────────────────────────────────┐
│          LibreHardwareMonitor.exe                        │
│          (以管理员权限运行)                              │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌──────┐  ┌──────┐  ┌──────┐  ┌──────┐              │
│  │ CPU  │  │ GPU  │  │ 硬盘  │  │ 主板 │              │
│  │传感器│  │传感器│  │传感器│  │传感器│              │
│  └──────┘  └──────┘  └──────┘  └──────┘              │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

### 核心模块说明

1. **main.go** - 应用程序入口
   - 系统托盘初始化
   - 定时器管理（5秒刷新）
   - 右键菜单处理

2. **temperature.go** - 温度数据获取
   - PowerShell WMI 查询
   - 传感器数据解析
   - 温度计算（最大值）

3. **temperature_windows.go** - Windows API 集成
   - 隐藏 PowerShell 窗口
   - CREATE_NO_WINDOW 标志

4. **icon_generator.go** - 动态图标生成
   - 温度计图形绘制
   - 颜色映射（温度 → 颜色）
   - ICO 格式转换

### 温度数据获取流程

```go
// 1. 执行 PowerShell 脚本查询 WMI
cmd := exec.Command("powershell", "-WindowStyle", "Hidden", "-Command", `
    Get-WmiObject -Namespace "root/LibreHardwareMonitor" -Class Sensor | 
    Where-Object {$_.SensorType -eq "Temperature"} | 
    ConvertTo-Json
`)

// 2. 隐藏窗口（Windows API）
hideWindow(cmd)

// 3. 解析 JSON 数据
var sensors []Sensor
json.Unmarshal(output, &sensors)

// 4. 分类传感器
for _, sensor := range sensors {
    if strings.Contains(sensor.Identifier, "/cpu/") {
        cpuTemps = append(cpuTemps, sensor.Value)
    } else if strings.Contains(sensor.Identifier, "/gpu/") {
        gpuTemps = append(gpuTemps, sensor.Value)
    } else if strings.Contains(sensor.Identifier, "/hdd/") {
        hddTemps = append(hddTemps, sensor.Value)
    }
}

// 5. 取最大值
temps.CPU = getMaxTemp(cpuTemps)
temps.GPU = getMaxTemp(gpuTemps)
temps.HDD = getMaxTemp(hddTemps)
```

### 图标生成算法

```go
// 1. 确定最高温度
maxTemp := max(cpuTemp, gpuTemp, hddTemp)

// 2. 温度到颜色映射
var liquidColor color.RGBA
switch {
case maxTemp == 0:
    liquidColor = gray      // 灰色：无数据
case maxTemp < 65:
    liquidColor = green     // 绿色：正常
case maxTemp < 75:
    liquidColor = yellow    // 黄色：警告
case maxTemp < 85:
    liquidColor = orange    // 橙色：较高
default:
    liquidColor = red       // 红色：危险
}

// 3. 绘制温度计
drawThermometer(img, maxTemp, liquidColor)
// - 温度计轮廓（灰色边框）
// - 底部圆形球体（液体颜色）
// - 液柱（高度映射 30-100°C）
// - 刻度标记

// 4. 转换为 ICO 格式
icoData := convertToICO(img)
```

##  项目结构

```
windows-hw-monitor/
 main.go                    # 主程序入口和系统托盘逻辑
 temperature.go             # 温度数据获取（PowerShell桥接）
 temperature_windows.go     # Windows API 窗口隐藏
 icon_generator.go          # 动态温度计图标生成
 icon.go                    # 静态图标（fallback）
 go.mod                     # Go 模块依赖
 go.sum                     # 依赖校验和
 hw-monitor.exe             # 编译后的可执行文件
 hw-monitor.log             # 运行日志（自动生成）
 README.md                  # 项目文档
```

##  依赖库

- **github.com/getlantern/systray** v1.2.2 - 系统托盘功能
- **github.com/StackExchange/wmi** v1.2.1 - WMI 查询（fallback）
- **golang.org/x/image** - 图像处理和图标生成

##  特性对比

| 功能 | 本工具 | HWiNFO | MSI Afterburner |
|------|--------|--------|-----------------|
| 系统托盘显示 |  |  |  |
| 动态图标变色 |  |  |  |
| CPU 温度 |  (最大值) |  |  |
| GPU 温度 |  (最大值) |  |  |
| 硬盘温度 |  (最大值) |  |  |
| 资源占用 | < 20MB | > 50MB | > 100MB |
| 开源免费 |  |  |  |
| 静默运行 |  |  |  |

##  更新日志

### v1.0.0 (2024-10-19)

** 新功能**
-  动态温度计图标，根据温度自动变色
-  支持 CPU、GPU、硬盘温度监控
-  通过 LibreHardwareMonitor WMI 接口获取数据
-  完全静默运行，无窗口闪烁
-  智能温度计算（取最大值）
-  温度为 0 时显示灰色图标（指示数据获取失败）

** 技术特性**
- 使用 PowerShell 桥接访问 WMI
- Windows API 隐藏执行窗口
- 动态生成 ICO 格式图标
- 5 秒自动刷新
- 详细日志记录

##  开发计划

### 近期计划
- [ ] 配置文件支持（自定义温度阈值）
- [ ] 多语言支持（中文/英文）
- [ ] 温度报警功能（超温通知）
- [ ] 自定义刷新间隔

### 长期计划
- [ ] 温度历史记录和图表
- [ ] 风扇转速监控
- [ ] 电压监控
- [ ] 系统信息面板
- [ ] 导出温度报告

##  贡献指南

欢迎提交 Issue 和 Pull Request！

### 提交 Bug

请包含以下信息：
1. Windows 版本
2. 硬件配置（CPU、GPU 型号）
3. LibreHardwareMonitor 版本
4. hw-monitor.log 日志文件内容
5. 问题截图

### 功能建议

在 Issues 中提出您的想法，我们会认真考虑！

##  许可证

MIT License - 详见 LICENSE 文件

##  致谢

- [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) - 硬件监控核心
- [systray](https://github.com/getlantern/systray) - 系统托盘支持
- [golang/image](https://pkg.go.dev/golang.org/x/image) - 图像处理

##  联系方式

- GitHub Issues: [提交问题](https://github.com/yourusername/windows-hw-monitor/issues)
- Email: your.email@example.com

---

** 如果这个项目对您有帮助，请给个 Star！**
