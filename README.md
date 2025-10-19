# Windows Hardware Monitor

English | [简体中文](README_CN.md)

A Windows system tray hardware temperature monitoring tool developed in Go, displaying real-time hardware temperatures with a dynamic thermometer icon.

## ✨ Features

- 🌡️ **Dynamic Thermometer Icon**: Auto-color-changing thermometer icon based on temperature
  - Green: < 65°C (Normal)
  - Yellow: 65-74°C (Warning)
  - Orange: 75-84°C (High)
  - Red: ≥ 85°C (Critical)
  - Gray: 0°C (Data unavailable)

- 📊 **Comprehensive Hardware Monitoring**
  - CPU Temperature (Auto-detects all cores, uses max value)
  - GPU Temperature (Supports NVIDIA/AMD, uses max value)
  - HDD Temperature (Supports HDD/SSD/NVMe, uses max value)

- 🎯 **Smart Display**
  - Icon shows the highest temperature across all hardware
  - Hover to view detailed temperature data
  - Auto-refresh every 5 seconds
  - Right-click menu for manual refresh and exit

- ⚡ **High Performance**
  - Completely silent operation, no window flashing
  - CPU usage < 1%
  - Memory footprint < 20MB
  - Does not affect daily work or gaming

## 📋 System Requirements

- Windows 7/8/10/11 (64-bit)
- **LibreHardwareMonitor** (Required)
- Go 1.21 or higher (Only for development)

## 🚀 Quick Start

### Step 1: Install LibreHardwareMonitor (Required)

**LibreHardwareMonitor is the data source for temperatures and must be installed and running first!**

1. **Download LibreHardwareMonitor**
   ```
   Official Download: https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases/latest
   ```
   - Download the latest ZIP file (e.g., `LibreHardwareMonitor-net472.zip`)
   - Extract to any directory (Recommended: `C:\Program Files\LibreHardwareMonitor\`)

2. **Run LibreHardwareMonitor with Administrator Privileges**
   
   **⚠️ Important: Must run as administrator, otherwise hardware sensors cannot be read!**
   
   - Right-click `LibreHardwareMonitor.exe`
   - Select **"Run as administrator"**
   - Click "Yes" when User Account Control (UAC) prompt appears

3. **Verify LibreHardwareMonitor is Running**
   
   - LibreHardwareMonitor icon will appear in system tray (bottom-right corner)
   - You can see temperature data for CPU, GPU, motherboard, etc.
   - **Keep LibreHardwareMonitor running in the background**

4. **(Optional) Set Auto-start on Boot**
   
   For convenience, you can make LibreHardwareMonitor start automatically:
   - In LibreHardwareMonitor: `Options` → `Run on Windows Startup`
   - Or add a shortcut to the startup folder:
     ```
     Windows + R → Type shell:startup → Paste LibreHardwareMonitor shortcut
     ```

### Step 2: Download and Run the Temperature Monitor

1. **Download Latest Release**
   ```
   Download hw-monitor.exe from the Releases page
   ```

2. **Run the Program**
   ```powershell
   # Method 1: Double-click to run
   Double-click hw-monitor.exe

   # Method 2: Command-line run
   .\hw-monitor.exe
   ```

3. **View Temperature Information**
   
   - A **colorful thermometer icon** will appear in the system tray
   - Icon color changes automatically based on the highest temperature
   - Hover to view detailed information:
     ```
     CPU: 69°C
     GPU: 67°C
     HDD: 49°C
     ```
   - Right-click the icon to:
     - 🔄 Manually refresh temperature
     - ❌ Exit the program

### Step 3: Verify It's Working

1. **Check Icon Color**
   - If displaying a **colored thermometer** (green/yellow/orange/red) → Working normally ✅
   - If displaying a **gray thermometer** → LibreHardwareMonitor not running or no data ❌

2. **View Log File** (Optional)
   ```powershell
   # View latest logs
   Get-Content hw-monitor.log -Encoding UTF8 -Tail 20
   ```
   
   Normal operation log example:
   ```
   📊 Found 56 temperature sensors via PowerShell
   ✓ CPU: 69.0°C (51 sensors, max value)
   ✓ GPU: 67.1°C (2 sensors, max value)
   ✓ HDD: 49.0°C (3 sensors, max value)
   ✅ Successfully retrieved temperatures from LibreHardwareMonitor (PowerShell)
   🌡️ Generated thermometer icon: Yellow liquid (CPU:69°C GPU:67°C HDD:49°C Max:69°C)
   ```

## ❓ FAQ

### Q1: Icon shows gray, temperature is 0°C?

**A:** This indicates temperature data cannot be retrieved. Please check:

1. ✅ Is LibreHardwareMonitor running?
   ```powershell
   # Check process
   Get-Process LibreHardwareMonitor -ErrorAction SilentlyContinue
   ```

2. ✅ Is LibreHardwareMonitor running with administrator privileges?
   - Must right-click → "Run as administrator"

3. ✅ Check log file for detailed errors
   ```powershell
   Get-Content hw-monitor.log -Encoding UTF8 -Tail 30
   ```

### Q2: Temperature data seems inaccurate?

**A:** The program uses the following strategy to retrieve temperatures:

- **CPU Temperature**: **Maximum value** from all CPU core sensors (hottest core)
- **GPU Temperature**: **Maximum value** from all GPU sensors
- **HDD Temperature**: **Maximum value** from all HDD sensors
- **Icon Display**: The **highest temperature** among CPU/GPU/HDD

This strategy ensures no overheating hardware is missed.

### Q3: Can't see the icon after starting the program?

**A:** You may need to:

1. Check the system tray overflow area (click the `^` icon on the taskbar)
2. Restart Windows Explorer:
   ```powershell
   Stop-Process -Name explorer -Force
   # Explorer will restart automatically
   ```

### Q4: How to auto-start on boot?

**A:** Two methods:

**Method 1: Startup Folder**
```powershell
# Open startup folder
explorer shell:startup

# Copy hw-monitor.exe shortcut to this folder
```

**Method 2: Task Scheduler**
1. Open "Task Scheduler" (Win + R → `taskschd.msc`)
2. Create Basic Task
3. Trigger: At log on
4. Action: Start a program → Select `hw-monitor.exe`

### Q5: How to uninstall?

**A:** 

1. Right-click system tray icon → Exit
2. Delete `hw-monitor.exe` file
3. (Optional) Delete `hw-monitor.log` log file
4. If you no longer need LibreHardwareMonitor, you can uninstall it too

### Q6: Why is LibreHardwareMonitor required?

**A:** 

Windows does not provide a standard hardware temperature interface. LibreHardwareMonitor is a mature open-source hardware monitoring tool that:

- ✅ Supports various CPUs (Intel, AMD)
- ✅ Supports various GPUs (NVIDIA, AMD, Intel)
- ✅ Supports HDDs, motherboards, memory, etc.
- ✅ Provides WMI interface for other programs to call
- ✅ Completely free and open-source

This program silently calls LibreHardwareMonitor's WMI interface via PowerShell to retrieve data.

## 🔧 Developer Guide

### Build Environment Setup

1. **Install Go**
   ```
   Download: https://go.dev/dl/
   Recommended: Go 1.21+
   ```

2. **Clone Project**
   ```powershell
   git clone https://github.com/yourusername/windows-hw-monitor.git
   cd windows-hw-monitor
   ```

3. **Install Dependencies**
   ```powershell
   go mod download
   ```

### Build and Run

```powershell
# Development mode (with console window)
go run .

# Build executable
go build -o hw-monitor.exe

# Build without console window (recommended)
go build -ldflags="-H windowsgui" -o hw-monitor.exe
```

### Technical Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    hw-monitor.exe                        │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌──────────────┐     ┌──────────────┐                 │
│  │   systray    │────▶│  Thermometer │                 │
│  │  System Tray │     │  Icon (Gen)  │                 │
│  └──────────────┘     └──────────────┘                 │
│         │                                                │
│         ▼                                                │
│  ┌──────────────────────────────────┐                  │
│  │  Temperature Data Retrieval      │                  │
│  │  (temperature.go)                │                  │
│  └──────────────────────────────────┘                  │
│         │                                                │
│         ▼                                                │
│  ┌──────────────────────────────────┐                  │
│  │   PowerShell Bridge              │                  │
│  │   (Hidden Execution)             │                  │
│  └──────────────────────────────────┘                  │
└─────────────────────────────────────────────────────────┘
                    │
                    ▼ WMI Query
┌─────────────────────────────────────────────────────────┐
│          LibreHardwareMonitor.exe                        │
│          (Running as Administrator)                      │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌──────┐  ┌──────┐  ┌──────┐  ┌──────┐              │
│  │ CPU  │  │ GPU  │  │ HDD  │  │ MB   │              │
│  │Sensor│  │Sensor│  │Sensor│  │Sensor│              │
│  └──────┘  └──────┘  └──────┘  └──────┘              │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

### Core Modules

1. **main.go** - Application entry point
   - System tray initialization
   - Timer management (5-second refresh)
   - Right-click menu handling

2. **temperature.go** - Temperature data retrieval
   - PowerShell WMI query
   - Sensor data parsing
   - Temperature calculation (max value)

3. **temperature_windows.go** - Windows API integration
   - Hide PowerShell window
   - CREATE_NO_WINDOW flag

4. **icon_generator.go** - Dynamic icon generation
   - Thermometer graphic drawing
   - Color mapping (temperature → color)
   - ICO format conversion

### Temperature Data Retrieval Flow

```go
// 1. Execute PowerShell script to query WMI
cmd := exec.Command("powershell", "-WindowStyle", "Hidden", "-Command", `
    Get-WmiObject -Namespace "root/LibreHardwareMonitor" -Class Sensor | 
    Where-Object {$_.SensorType -eq "Temperature"} | 
    ConvertTo-Json
`)

// 2. Hide window (Windows API)
hideWindow(cmd)

// 3. Parse JSON data
var sensors []Sensor
json.Unmarshal(output, &sensors)

// 4. Classify sensors
for _, sensor := range sensors {
    if strings.Contains(sensor.Identifier, "/cpu/") {
        cpuTemps = append(cpuTemps, sensor.Value)
    } else if strings.Contains(sensor.Identifier, "/gpu/") {
        gpuTemps = append(gpuTemps, sensor.Value)
    } else if strings.Contains(sensor.Identifier, "/hdd/") {
        hddTemps = append(hddTemps, sensor.Value)
    }
}

// 5. Get max values
temps.CPU = getMaxTemp(cpuTemps)
temps.GPU = getMaxTemp(gpuTemps)
temps.HDD = getMaxTemp(hddTemps)
```

### Icon Generation Algorithm

```go
// 1. Determine highest temperature
maxTemp := max(cpuTemp, gpuTemp, hddTemp)

// 2. Temperature to color mapping
var liquidColor color.RGBA
switch {
case maxTemp == 0:
    liquidColor = gray      // Gray: No data
case maxTemp < 65:
    liquidColor = green     // Green: Normal
case maxTemp < 75:
    liquidColor = yellow    // Yellow: Warning
case maxTemp < 85:
    liquidColor = orange    // Orange: High
default:
    liquidColor = red       // Red: Critical
}

// 3. Draw thermometer
drawThermometer(img, maxTemp, liquidColor)
// - Thermometer outline (gray border)
// - Bottom circular bulb (liquid color)
// - Liquid column (height mapped from 30-100°C)
// - Scale marks

// 4. Convert to ICO format
icoData := convertToICO(img)
```

## 📁 Project Structure

```
windows-hw-monitor/
├── main.go                    # Main entry and system tray logic
├── temperature.go             # Temperature data retrieval (PowerShell bridge)
├── temperature_windows.go     # Windows API window hiding
├── icon_generator.go          # Dynamic thermometer icon generation
├── icon.go                    # Static icon (fallback)
├── go.mod                     # Go module dependencies
├── go.sum                     # Dependency checksums
├── hw-monitor.exe             # Compiled executable
├── hw-monitor.log             # Runtime log (auto-generated)
├── README.md                  # Project documentation (English)
└── README_CN.md               # Project documentation (Chinese)
```

## 📦 Dependencies

- **github.com/getlantern/systray** v1.2.2 - System tray functionality
- **github.com/StackExchange/wmi** v1.2.1 - WMI query (fallback)
- **golang.org/x/image** - Image processing and icon generation

## 🎯 Feature Comparison

| Feature | This Tool | HWiNFO | MSI Afterburner |
|---------|-----------|--------|-----------------|
| System Tray Display | ✅ | ✅ | ✅ |
| Dynamic Icon Color | ✅ | ❌ | ❌ |
| CPU Temperature | ✅ (Max) | ✅ | ✅ |
| GPU Temperature | ✅ (Max) | ✅ | ✅ |
| HDD Temperature | ✅ (Max) | ✅ | ❌ |
| Resource Usage | < 20MB | > 50MB | > 100MB |
| Open Source | ✅ | ❌ | ✅ |
| Silent Operation | ✅ | ❌ | ❌ |

## 🔄 Changelog

### v1.0.0 (2024-10-19)

**✨ New Features**
- ✅ Dynamic thermometer icon with auto-color-changing based on temperature
- ✅ Support for CPU, GPU, and HDD temperature monitoring
- ✅ Retrieve data via LibreHardwareMonitor WMI interface
- ✅ Completely silent operation, no window flashing
- ✅ Smart temperature calculation (max values)
- ✅ Gray icon when temperature is 0 (indicates data retrieval failure)

**🔧 Technical Features**
- PowerShell bridge for WMI access
- Windows API for hidden window execution
- Dynamic ICO format icon generation
- 5-second auto-refresh
- Detailed logging

## 🚀 Development Roadmap

### Near-term Plans
- [ ] Configuration file support (custom temperature thresholds)
- [ ] Multi-language support (Chinese/English)
- [ ] Temperature alert functionality (high temperature notifications)
- [ ] Custom refresh interval

### Long-term Plans
- [ ] Temperature history and graphs
- [ ] Fan speed monitoring
- [ ] Voltage monitoring
- [ ] System information panel
- [ ] Export temperature reports

## 🤝 Contributing

Issues and Pull Requests are welcome!

### Reporting Bugs

Please include the following information:
1. Windows version
2. Hardware configuration (CPU, GPU model)
3. LibreHardwareMonitor version
4. hw-monitor.log log file content
5. Screenshots of the issue

### Feature Suggestions

Share your ideas in Issues, and we'll carefully consider them!

## 📄 License

MIT License - See LICENSE file for details

## 🙏 Acknowledgments

- [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) - Hardware monitoring core
- [systray](https://github.com/getlantern/systray) - System tray support
- [golang/image](https://pkg.go.dev/golang.org/x/image) - Image processing

## 📧 Contact

- GitHub Issues: [Submit Issue](https://github.com/yourusername/windows-hw-monitor/issues)
- Email: your.email@example.com

---

**⭐ If this project helps you, please give it a Star!**
