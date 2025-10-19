package main

import (
	"log"
	"os"
)

// loadIconFromFile 从文件加载图标
func loadIconFromFile(filename string) ([]byte, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Printf("⚠️ 无法加载图标文件 %s: %v", filename, err)
		return nil, err
	}
	log.Printf("✅ 成功加载图标文件: %s (%d 字节)", filename, len(data))
	return data, nil
}

// getIconData 获取图标数据（优先使用外部文件，失败则使用内置图标）
func getIconData() []byte {
	// 尝试加载外部图标文件
	if data, err := loadIconFromFile("icon.ico"); err == nil {
		return data
	}
	
	// 如果外部文件不存在，使用内置的简单图标
	log.Println("使用内置简单图标")
	return getSimpleIcon()
}
