package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os/exec"
	"strings"
	"time"

	"github.com/StackExchange/wmi"
)

// TemperatureData 存储系统温度数据
type TemperatureData struct {
	CPU         float64
	GPU         float64
	Motherboard float64
	HDD         float64  // 硬盘温度
	CPUFan      float64  // CPU 风扇转速 (RPM)
	GPUFan      float64  // GPU 风扇转速 (RPM)
}

// Win32_TemperatureProbe WMI温度探测器结构
type Win32_TemperatureProbe struct {
	Name               string
	CurrentReading     int32
	Description        string
}

// MSAcpi_ThermalZoneTemperature ACPI热区温度结构
type MSAcpi_ThermalZoneTemperature struct {
	CurrentTemperature uint32
	InstanceName       string
}

// LibreHardwareMonitorSensor LibreHardwareMonitor 传感器结构
type LibreHardwareMonitorSensor struct {
	Name       string
	Value      float32
	SensorType string
	Parent     string
	Identifier string
}

// GetSystemTemperatures 获取系统温度信息
func GetSystemTemperatures() (*TemperatureData, error) {
	temps := &TemperatureData{
		CPU:         0,
		GPU:         0,
		Motherboard: 0,
		HDD:         0,
	}

	// 优先尝试通过 PowerShell 从 LibreHardwareMonitor 获取温度
	err := getTemperaturesFromLibreHardwareMonitorViaPowerShell(temps)
	if err == nil && (temps.CPU > 0 || temps.GPU > 0 || temps.HDD > 0) {
		log.Println("✅ 成功从 LibreHardwareMonitor (PowerShell) 获取温度")
		return temps, nil
	}
	log.Printf("LibreHardwareMonitor (PowerShell) 获取失败: %v", err)

	// 尝试通过标准 WMI 获取温度
	err = getTemperaturesFromWMI(temps)
	if err == nil && (temps.CPU > 0 || temps.GPU > 0) {
		log.Println("✅ 成功从标准 WMI 获取温度")
		return temps, nil
	}
	log.Printf("标准 WMI 获取失败: %v", err)

	// 如果都失败，返回 0 值（不使用模拟数据）
	log.Println("❌ 无法获取温度数据，所有温度为 0")
	return temps, nil
}

// PowerShellSensor PowerShell 返回的传感器结构
type PowerShellSensor struct {
	Name       string  `json:"Name"`
	Value      float64 `json:"Value"`
	Parent     string  `json:"Parent"`
	Identifier string  `json:"Identifier"`
	Type       string  `json:"Type"` // "Temperature" 或 "Fan"
}

// getTemperaturesFromLibreHardwareMonitorViaPowerShell 通过 PowerShell 从 LibreHardwareMonitor 获取温度和风扇数据
func getTemperaturesFromLibreHardwareMonitorViaPowerShell(temps *TemperatureData) error {
	// PowerShell 脚本 - 同时获取温度和风扇数据
	script := `
		$allSensors = Get-WmiObject -Namespace "root/LibreHardwareMonitor" -Class Sensor -ErrorAction Stop
		$tempSensors = $allSensors | Where-Object {$_.SensorType -eq "Temperature"} | Select-Object Name, Value, Parent, Identifier, @{Name="Type"; Expression={"Temperature"}}
		$fanSensors = $allSensors | Where-Object {$_.SensorType -eq "Fan" -or $_.Name -like "*Fan*" -or $_.Name -like "*RPM*"} | Select-Object Name, Value, Parent, Identifier, @{Name="Type"; Expression={"Fan"}}
		
		$combined = @($tempSensors) + @($fanSensors)
		$combined | ConvertTo-Json -Compress
	`
	
	// 执行 PowerShell（完全隐藏窗口）
	cmd := exec.Command("powershell", "-WindowStyle", "Hidden", "-NoProfile", "-NonInteractive", "-Command", script)
	
	// Windows 特定：设置不创建窗口
	hideWindow(cmd)
	
	output, err := cmd.Output()
	
	if err != nil {
		return fmt.Errorf("PowerShell 执行失败: %v", err)
	}
	
	// 解析 JSON
	var sensors []PowerShellSensor
	err = json.Unmarshal(output, &sensors)
	if err != nil {
		return fmt.Errorf("JSON 解析失败: %v", err)
	}
	
	if len(sensors) == 0 {
		return fmt.Errorf("没有找到温度传感器")
	}
	
	log.Printf("📊 通过 PowerShell 找到 %d 个温度传感器", len(sensors))
	
	// 分类温度和风扇
	cpuTemps := []float64{}
	gpuTemps := []float64{}
	hddTemps := []float64{}
	cpuFans := []float64{}
	gpuFans := []float64{}
	
	for _, sensor := range sensors {
		nameLower := strings.ToLower(sensor.Name)
		identifierLower := strings.ToLower(sensor.Identifier)
		parentLower := strings.ToLower(sensor.Parent)
		typeLower := strings.ToLower(sensor.Type)
		
		// 处理温度传感器
		if typeLower == "temperature" {
			// CPU 温度
			if strings.Contains(identifierLower, "/intelcpu/") || 
			   strings.Contains(identifierLower, "/amdcpu/") ||
			   strings.Contains(parentLower, "cpu") ||
			   strings.Contains(nameLower, "cpu package") ||
			   strings.Contains(nameLower, "core average") {
				cpuTemps = append(cpuTemps, sensor.Value)
			}
			
			// GPU 温度
			if strings.Contains(identifierLower, "/gpu") || 
			   strings.Contains(identifierLower, "nvidia") ||
			   strings.Contains(identifierLower, "amdgpu") ||
			   strings.Contains(nameLower, "gpu core") {
				gpuTemps = append(gpuTemps, sensor.Value)
			}
			
			// 硬盘温度
			if strings.Contains(identifierLower, "/hdd/") ||
			   strings.Contains(identifierLower, "/nvme/") ||
			   strings.Contains(identifierLower, "/sata/") ||
			   strings.Contains(identifierLower, "storage") ||
			   strings.Contains(nameLower, "temperature") && (
				   strings.Contains(parentLower, "disk") ||
				   strings.Contains(parentLower, "ssd") ||
				   strings.Contains(parentLower, "nvme")) {
				hddTemps = append(hddTemps, sensor.Value)
			}
		}
		
		// 处理风扇传感器
		if typeLower == "fan" {
			// CPU 风扇
			if strings.Contains(identifierLower, "/cpu") ||
			   strings.Contains(parentLower, "cpu") ||
			   strings.Contains(nameLower, "cpu fan") ||
			   (strings.Contains(nameLower, "fan") && strings.Contains(nameLower, "#1")) {
				cpuFans = append(cpuFans, sensor.Value)
			}
			
			// GPU 风扇
			if strings.Contains(identifierLower, "/gpu") ||
			   strings.Contains(parentLower, "gpu") ||
			   strings.Contains(parentLower, "nvidia") ||
			   strings.Contains(parentLower, "amd") ||
			   strings.Contains(nameLower, "gpu fan") {
				gpuFans = append(gpuFans, sensor.Value)
			}
		}
	}
	
	// 使用最大值（按需求）
	if len(cpuTemps) > 0 {
		temps.CPU = getMaxTemp(cpuTemps)
		log.Printf("  ✓ CPU: %.1f°C (%d 个传感器，取最大值)", temps.CPU, len(cpuTemps))
	}
	if len(gpuTemps) > 0 {
		temps.GPU = getMaxTemp(gpuTemps)
		log.Printf("  ✓ GPU: %.1f°C (%d 个传感器，取最大值)", temps.GPU, len(gpuTemps))
	}
	if len(hddTemps) > 0 {
		temps.HDD = getMaxTemp(hddTemps)
		log.Printf("  ✓ 硬盘: %.1f°C (%d 个传感器，取最大值)", temps.HDD, len(hddTemps))
	}
	
	// 处理风扇转速（取最大值）
	if len(cpuFans) > 0 {
		temps.CPUFan = getMaxTemp(cpuFans)
		log.Printf("  ✓ CPU 风扇: %.0f RPM (%d 个传感器)", temps.CPUFan, len(cpuFans))
	}
	if len(gpuFans) > 0 {
		temps.GPUFan = getMaxTemp(gpuFans)
		log.Printf("  ✓ GPU 风扇: %.0f RPM (%d 个传感器)", temps.GPUFan, len(gpuFans))
	}
	
	if temps.CPU == 0 && temps.GPU == 0 && temps.HDD == 0 {
		return fmt.Errorf("无法识别有效的温度传感器")
	}
	
	return nil
}

// getTemperaturesFromLibreHardwareMonitor 从 LibreHardwareMonitor 获取温度数据
func getTemperaturesFromLibreHardwareMonitor(temps *TemperatureData) error {
	var sensors []LibreHardwareMonitorSensor
	
	// 查询 LibreHardwareMonitor 的温度传感器
	err := wmi.Query(
		"SELECT * FROM Sensor WHERE SensorType='Temperature'",
		&sensors,
		"root\\LibreHardwareMonitor",
	)
	
	if err != nil {
		return fmt.Errorf("LibreHardwareMonitor WMI 查询失败: %v", err)
	}

	if len(sensors) == 0 {
		return fmt.Errorf("LibreHardwareMonitor 没有返回温度传感器数据")
	}

	log.Printf("📊 从 LibreHardwareMonitor 找到 %d 个温度传感器", len(sensors))

	// 用于统计各类温度
	cpuTemps := []float64{}
	gpuTemps := []float64{}
	motherboardTemps := []float64{}

	for _, sensor := range sensors {
		temp := float64(sensor.Value)
		nameLower := strings.ToLower(sensor.Name)
		identifierLower := strings.ToLower(sensor.Identifier)
		parentLower := strings.ToLower(sensor.Parent)

		log.Printf("  传感器: %s = %.1f°C (ID: %s, Parent: %s)", 
			sensor.Name, temp, sensor.Identifier, sensor.Parent)

		// 识别 CPU 温度
		if strings.Contains(identifierLower, "cpu") || 
		   strings.Contains(parentLower, "cpu") ||
		   strings.Contains(nameLower, "cpu package") ||
		   strings.Contains(nameLower, "core average") {
			cpuTemps = append(cpuTemps, temp)
		}

		// 识别 GPU 温度
		if strings.Contains(identifierLower, "gpu") || 
		   strings.Contains(parentLower, "gpu") ||
		   strings.Contains(nameLower, "gpu core") ||
		   strings.Contains(identifierLower, "nvapi") ||
		   strings.Contains(identifierLower, "amdgpu") {
			gpuTemps = append(gpuTemps, temp)
		}

		// 识别主板温度
		if strings.Contains(identifierLower, "motherboard") ||
		   strings.Contains(parentLower, "mainboard") ||
		   strings.Contains(nameLower, "motherboard") ||
		   strings.Contains(identifierLower, "lpc") {
			motherboardTemps = append(motherboardTemps, temp)
		}
	}

	// 取平均值或最大值
	if len(cpuTemps) > 0 {
		temps.CPU = getReasonableTemp(cpuTemps)
		log.Printf("  ✓ CPU 温度: %.1f°C (来自 %d 个传感器)", temps.CPU, len(cpuTemps))
	}
	if len(gpuTemps) > 0 {
		temps.GPU = getReasonableTemp(gpuTemps)
		log.Printf("  ✓ GPU 温度: %.1f°C (来自 %d 个传感器)", temps.GPU, len(gpuTemps))
	}
	if len(motherboardTemps) > 0 {
		temps.Motherboard = getAverageTemp(motherboardTemps)
		log.Printf("  ✓ 主板温度: %.1f°C (来自 %d 个传感器)", temps.Motherboard, len(motherboardTemps))
	}

	if temps.CPU == 0 && temps.GPU == 0 && temps.Motherboard == 0 {
		return fmt.Errorf("无法识别有效的温度传感器")
	}

	return nil
}

// getMaxTemp 获取温度数组中的最大值
func getMaxTemp(temps []float64) float64 {
	if len(temps) == 0 {
		return 0
	}
	max := temps[0]
	for _, t := range temps {
		if t > max {
			max = t
		}
	}
	return max
}

// getReasonableTemp 获取合理的温度值（排除异常值后取平均）
func getReasonableTemp(temps []float64) float64 {
	if len(temps) == 0 {
		return 0
	}
	
	// 如果只有1-2个传感器，直接返回最大值
	if len(temps) <= 2 {
		return getMaxTemp(temps)
	}
	
	// 先计算平均值
	avg := getAverageTemp(temps)
	
	// 过滤掉异常值（超过平均值+20度的视为异常）
	validTemps := []float64{}
	for _, t := range temps {
		if t < avg+20 && t > 0 {
			validTemps = append(validTemps, t)
		}
	}
	
	// 如果过滤后没有有效值，返回原始平均值
	if len(validTemps) == 0 {
		return avg
	}
	
	// 返回有效温度的平均值
	return getAverageTemp(validTemps)
}

// getAverageTemp 获取温度数组的平均值
func getAverageTemp(temps []float64) float64 {
	if len(temps) == 0 {
		return 0
	}
	sum := 0.0
	for _, t := range temps {
		sum += t
	}
	return sum / float64(len(temps))
}

// getTemperaturesFromWMI 从WMI获取温度数据
func getTemperaturesFromWMI(temps *TemperatureData) error {
	foundTemp := false

	// 尝试从 MSAcpi_ThermalZoneTemperature 获取
	var thermalZones []MSAcpi_ThermalZoneTemperature
	err := wmi.Query("SELECT * FROM MSAcpi_ThermalZoneTemperature", &thermalZones, "root\\wmi")
	
	if err == nil && len(thermalZones) > 0 {
		log.Printf("找到 %d 个热区传感器", len(thermalZones))
		// 将开尔文温度转换为摄氏度
		// MSAcpi返回的温度单位是0.1开尔文
		for i, zone := range thermalZones {
			tempCelsius := float64(zone.CurrentTemperature)/10.0 - 273.15
			log.Printf("热区 %d (%s): %.1f°C", i, zone.InstanceName, tempCelsius)
			if tempCelsius > 0 && tempCelsius < 150 {
				if i == 0 {
					temps.CPU = tempCelsius
					foundTemp = true
				} else if i == 1 {
					temps.GPU = tempCelsius
					foundTemp = true
				} else if i == 2 {
					temps.Motherboard = tempCelsius
					foundTemp = true
				}
			}
		}
		if foundTemp {
			return nil
		}
	} else if err != nil {
		log.Printf("MSAcpi_ThermalZoneTemperature 查询失败: %v", err)
	}

	// 尝试从 Win32_TemperatureProbe 获取
	var probes []Win32_TemperatureProbe
	err = wmi.Query("SELECT * FROM Win32_TemperatureProbe", &probes)
	
	if err == nil && len(probes) > 0 {
		log.Printf("找到 %d 个温度探测器", len(probes))
		for i, probe := range probes {
			tempCelsius := float64(probe.CurrentReading) / 10.0
			log.Printf("探测器 %d (%s): %.1f°C", i, probe.Name, tempCelsius)
			if tempCelsius > 0 && tempCelsius < 150 {
				temps.CPU = tempCelsius
				foundTemp = true
				break
			}
		}
		if foundTemp {
			return nil
		}
	} else if err != nil {
		log.Printf("Win32_TemperatureProbe 查询失败: %v", err)
	}

	return fmt.Errorf("无法从WMI获取有效温度数据")
}

// 以下是模拟温度函数，用于在无法获取真实温度时提供演示数据
// 在实际生产环境中，建议使用 OpenHardwareMonitor 或 LibreHardwareMonitor 的API

var (
	startTime  = time.Now()
	rng        = rand.New(rand.NewSource(time.Now().UnixNano()))
	baseCPU    = 45.0 + rng.Float64()*10.0  // 45-55基础温度
	baseGPU    = 40.0 + rng.Float64()*10.0  // 40-50基础温度
	baseMotherboard = 35.0 + rng.Float64()*5.0   // 35-40基础温度
)

func getSimulatedCPUTemp() float64 {
	// 模拟CPU温度在基础温度±15度之间波动
	elapsed := time.Since(startTime).Seconds()
	wave := 15.0 * (0.5 + 0.5*float64(int(elapsed)%30)/30.0)
	noise := (rng.Float64() - 0.5) * 3.0
	return baseCPU + wave + noise
}

func getSimulatedGPUTemp() float64 {
	// 模拟GPU温度在基础温度±12度之间波动
	elapsed := time.Since(startTime).Seconds()
	wave := 12.0 * (0.5 + 0.5*float64(int(elapsed*1.5)%25)/25.0)
	noise := (rng.Float64() - 0.5) * 2.5
	return baseGPU + wave + noise
}

func getSimulatedMotherboardTemp() float64 {
	// 模拟主板温度在基础温度±8度之间波动
	elapsed := time.Since(startTime).Seconds()
	wave := 8.0 * (0.5 + 0.5*float64(int(elapsed*0.8)%20)/20.0)
	noise := (rng.Float64() - 0.5) * 2.0
	return baseMotherboard + wave + noise
}
