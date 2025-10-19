package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/getlantern/systray"
)

func main() {
	// 创建日志文件
	logFile, err := os.OpenFile("hw-monitor.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		log.SetOutput(logFile)
		defer logFile.Close()
	}
	
	log.Println("硬件监控工具启动...")
	systray.Run(onReady, onExit)
}

func onReady() {
	// 设置初始图标（使用简单的静态图标）
	systray.SetIcon(getSimpleIcon())
	systray.SetTooltip("正在加载温度数据...")
	log.Println("系统托盘初始化完成")

	// 创建菜单项
	mRefresh := systray.AddMenuItem("刷新温度", "立即刷新温度数据")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "退出程序")

	// 立即更新一次温度（显示图标）
	go func() {
		time.Sleep(500 * time.Millisecond)
		updateTooltip()
	}()

	// 启动温度监控协程
	go updateTemperature()

	// 处理菜单点击事件
	go func() {
		for {
			select {
			case <-mRefresh.ClickedCh:
				updateTooltip()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {
	log.Println("硬件监控工具已退出")
}

func updateTemperature() {
	// 每5秒更新一次温度（降低 PowerShell 调用频率，减少系统负载）
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		updateTooltip()
		<-ticker.C
	}
}

func updateTooltip() {
	temps, err := GetSystemTemperatures()
	if err != nil {
		log.Printf("获取温度失败: %v", err)
		systray.SetTooltip("硬件温度监控工具\n温度获取失败")
		return
	}

	// 记录温度和风扇转速
	fanInfo := ""
	if temps.CPUFan > 0 || temps.GPUFan > 0 {
		fanInfo = fmt.Sprintf(", CPU风扇: %.0f RPM, GPU风扇: %.0f RPM", temps.CPUFan, temps.GPUFan)
	}
	log.Printf("当前温度 - CPU: %.1f°C, GPU: %.1f°C, 硬盘: %.1f°C%s", 
		temps.CPU, temps.GPU, temps.HDD, fanInfo)

	// 生成包含温度的图标（使用所有温度的最大值，风扇不影响颜色）
	icon := generateTempIcon(temps.CPU, temps.GPU, temps.HDD)
	systray.SetIcon(icon)

	// 设置工具提示（鼠标悬停时显示）
	tooltip := "硬件温度监控\n━━━━━━━━━━━━━━\n"
	tooltip += fmt.Sprintf("🌡️ CPU: %.1f°C\n", temps.CPU)
	tooltip += fmt.Sprintf("🌡️ GPU: %.1f°C\n", temps.GPU)
	tooltip += fmt.Sprintf("🌡️ 硬盘: %.1f°C\n", temps.HDD)
	
	// 如果有风扇数据，添加风扇转速信息
	if temps.CPUFan > 0 || temps.GPUFan > 0 {
		tooltip += "━━━━━━━━━━━━━━\n"
		if temps.CPUFan > 0 {
			tooltip += fmt.Sprintf("🌀 CPU 风扇: %.0f RPM\n", temps.CPUFan)
		}
		if temps.GPUFan > 0 {
			tooltip += fmt.Sprintf("🌀 GPU 风扇: %.0f RPM\n", temps.GPUFan)
		}
	}
	
	tooltip += "━━━━━━━━━━━━━━\n"
	tooltip += fmt.Sprintf("⏰ 更新: %s", time.Now().Format("15:04:05"))

	systray.SetTooltip(tooltip)
	
	fanLogInfo := ""
	if temps.CPUFan > 0 || temps.GPUFan > 0 {
		fanLogInfo = fmt.Sprintf(", 风扇: CPU %.0f/GPU %.0f RPM", temps.CPUFan, temps.GPUFan)
	}
	log.Printf("✅ 更新托盘图标 - CPU: %.0f°C, GPU: %.0f°C, 硬盘: %.0f°C%s", 
		temps.CPU, temps.GPU, temps.HDD, fanLogInfo)
}
