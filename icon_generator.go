package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// generateTempIcon 生成温度计图标
func generateTempIcon(cpuTemp, gpuTemp, hddTemp float64) []byte {
	// 创建 32x32 的图像（标准托盘图标大小）
	width, height := 32, 32
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 设置透明背景
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 0})
		}
	}

	// 使用 CPU、GPU、硬盘的最大值
	maxTemp := cpuTemp
	if gpuTemp > maxTemp {
		maxTemp = gpuTemp
	}
	if hddTemp > maxTemp {
		maxTemp = hddTemp
	}

	// 根据温度选择液柱颜色
	var liquidColor color.RGBA
	var colorName string
	
	switch {
	case maxTemp >= 85:
		liquidColor = color.RGBA{220, 20, 20, 255} // 红色 - 危险
		colorName = "红色"
	case maxTemp >= 75:
		liquidColor = color.RGBA{255, 140, 0, 255} // 橙色 - 高温
		colorName = "橙色"
	case maxTemp >= 65:
		liquidColor = color.RGBA{255, 200, 0, 255} // 黄色 - 警告
		colorName = "黄色"
	case maxTemp > 0:
		liquidColor = color.RGBA{50, 200, 50, 255} // 绿色 - 正常
		colorName = "绿色"
	default:
		// 温度为 0，表示获取失败
		liquidColor = color.RGBA{128, 128, 128, 255} // 灰色 - 错误
		colorName = "灰色(无数据)"
	}

	log.Printf("🌡️ 生成温度计图标: %s液柱 (CPU:%.0f°C GPU:%.0f°C 硬盘:%.0f°C 最高:%.0f°C)", 
		colorName, cpuTemp, gpuTemp, hddTemp, maxTemp)

	// 绘制温度计图标
	drawThermometer(img, maxTemp, liquidColor)

	// 将图像转换为 ICO 格式（Windows 托盘需要）
	icoData := convertToICO(img)
	if icoData == nil {
		log.Printf("❌ 生成图标失败")
		return getSimpleIcon() // 失败时返回简单图标
	}

	return icoData
}

// drawThermometer 绘制温度计图标
func drawThermometer(img *image.RGBA, temp float64, liquidColor color.RGBA) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	
	// 温度计参数
	centerX := width / 2
	tubeWidth := width / 4        // 温度计管子宽度
	tubeTop := height / 5         // 管子顶部位置
	tubeBottom := height * 3 / 5  // 管子底部位置（球体开始位置）
	bulbRadius := width / 4       // 底部球体半径
	bulbCenterY := height * 4 / 5 // 球体中心位置
	
	// 边框颜色（深灰色）
	borderColor := color.RGBA{80, 80, 80, 255}
	
	// 背景色（浅灰色，代表空的部分）
	emptyColor := color.RGBA{200, 200, 200, 180}
	
	// 1. 绘制温度计球体（底部）
	for y := bulbCenterY - bulbRadius; y <= bulbCenterY + bulbRadius; y++ {
		for x := centerX - bulbRadius; x <= centerX + bulbRadius; x++ {
			if y < 0 || y >= height || x < 0 || x >= width {
				continue
			}
			dx := x - centerX
			dy := y - bulbCenterY
			dist := dx*dx + dy*dy
			
			if dist <= bulbRadius*bulbRadius {
				if dist <= (bulbRadius-2)*(bulbRadius-2) {
					// 球体内部 - 始终填充液体颜色
					img.Set(x, y, liquidColor)
				} else {
					// 球体边框
					img.Set(x, y, borderColor)
				}
			}
		}
	}
	
	// 2. 绘制温度计管子（垂直部分）
	for y := tubeTop; y < tubeBottom; y++ {
		for x := centerX - tubeWidth/2; x <= centerX + tubeWidth/2; x++ {
			if x < 0 || x >= width {
				continue
			}
			// 边框
			if x == centerX-tubeWidth/2 || x == centerX+tubeWidth/2 {
				img.Set(x, y, borderColor)
			} else {
				// 管子内部 - 根据温度填充
				// 温度范围：0-100°C 映射到管子高度
				tempRatio := (temp - 30.0) / 70.0 // 30-100°C 映射到 0-1
				if tempRatio < 0 {
					tempRatio = 0
				}
				if tempRatio > 1 {
					tempRatio = 1
				}
				
				// 计算液柱高度（从下往上）
				liquidHeight := int(float64(tubeBottom-tubeTop) * tempRatio)
				liquidTop := tubeBottom - liquidHeight
				
				if y >= liquidTop {
					// 填充液体颜色
					img.Set(x, y, liquidColor)
				} else {
					// 空的部分
					img.Set(x, y, emptyColor)
				}
			}
		}
	}
	
	// 3. 绘制温度计顶部（圆形封口）
	topRadius := tubeWidth / 2
	for y := tubeTop - topRadius; y <= tubeTop + topRadius; y++ {
		for x := centerX - topRadius; x <= centerX + topRadius; x++ {
			if y < 0 || y >= height || x < 0 || x >= width {
				continue
			}
			dx := x - centerX
			dy := y - tubeTop
			dist := dx*dx + dy*dy
			
			if dist <= topRadius*topRadius {
				if dist <= (topRadius-1)*(topRadius-1) {
					// 内部空的
					img.Set(x, y, emptyColor)
				} else {
					// 边框
					img.Set(x, y, borderColor)
				}
			}
		}
	}
	
	// 4. 绘制刻度线（可选，右侧3条小横线）
	markLength := 3
	marks := []int{
		tubeTop + (tubeBottom-tubeTop)/4,
		tubeTop + (tubeBottom-tubeTop)/2,
		tubeTop + 3*(tubeBottom-tubeTop)/4,
	}
	
	for _, markY := range marks {
		for x := centerX + tubeWidth/2 + 1; x <= centerX + tubeWidth/2 + markLength; x++ {
			if x < width {
				img.Set(x, markY, borderColor)
			}
		}
	}
}

// convertToICO 将 RGBA 图像转换为 ICO 格式
func convertToICO(img *image.RGBA) []byte {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	// 先转换为 PNG
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		log.Printf("❌ PNG 编码失败: %v", err)
		return nil
	}
	pngData := pngBuf.Bytes()

	// 构建 ICO 文件格式
	var buf bytes.Buffer

	// ICO 文件头 (6 字节)
	buf.Write([]byte{0, 0})      // 保留字段
	buf.Write([]byte{1, 0})      // 图标类型 (1=ICO)
	buf.Write([]byte{1, 0})      // 图标数量

	// 图标目录条目 (16 字节)
	buf.WriteByte(byte(width))                    // 宽度
	buf.WriteByte(byte(height))                   // 高度
	buf.WriteByte(0)                              // 颜色数 (0=真彩色)
	buf.WriteByte(0)                              // 保留
	buf.Write([]byte{1, 0})                       // 颜色平面
	buf.Write([]byte{32, 0})                      // 位深度 (32 位)
	
	// PNG 数据大小（小端序，4 字节）
	size := uint32(len(pngData))
	buf.WriteByte(byte(size))
	buf.WriteByte(byte(size >> 8))
	buf.WriteByte(byte(size >> 16))
	buf.WriteByte(byte(size >> 24))
	
	// PNG 数据偏移（小端序，4 字节）
	offset := uint32(22) // 6 (文件头) + 16 (目录条目)
	buf.WriteByte(byte(offset))
	buf.WriteByte(byte(offset >> 8))
	buf.WriteByte(byte(offset >> 16))
	buf.WriteByte(byte(offset >> 24))

	// 写入 PNG 数据
	buf.Write(pngData)

	return buf.Bytes()
}

// drawRoundedRect 绘制圆角矩形背景
func drawRoundedRect(img *image.RGBA, col color.RGBA) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	
	// 圆角半径
	radius := 4
	
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// 判断是否在圆角区域
			inCorner := false
			
			// 左上角
			if x < radius && y < radius {
				dx, dy := radius-x, radius-y
				if dx*dx+dy*dy > radius*radius {
					inCorner = true
				}
			}
			// 右上角
			if x >= width-radius && y < radius {
				dx, dy := x-(width-radius-1), radius-y
				if dx*dx+dy*dy > radius*radius {
					inCorner = true
				}
			}
			// 左下角
			if x < radius && y >= height-radius {
				dx, dy := radius-x, y-(height-radius-1)
				if dx*dx+dy*dy > radius*radius {
					inCorner = true
				}
			}
			// 右下角
			if x >= width-radius && y >= height-radius {
				dx, dy := x-(width-radius-1), y-(height-radius-1)
				if dx*dx+dy*dy > radius*radius {
					inCorner = true
				}
			}
			
			if !inCorner {
				img.Set(x, y, col)
			} else {
				// 圆角外设置为透明
				img.Set(x, y, color.RGBA{0, 0, 0, 0})
			}
		}
	}
}

// drawLargeNumber 绘制大号温度数字
func drawLargeNumber(img *image.RGBA, text string, width, height int) {
	// 使用 basicfont.Face7x13，每个字符宽7像素，高13像素
	charWidth := 7
	charHeight := 13
	
	textWidth := len(text) * charWidth
	
	// 计算文字起始位置（居中）
	x := (width - textWidth) / 2
	y := (height + charHeight) / 2 - 1
	
	// 绘制黑色描边（增强可读性）
	offsets := []struct{ dx, dy int }{
		{-1, -1}, {0, -1}, {1, -1},
		{-1, 0}, {1, 0},
		{-1, 1}, {0, 1}, {1, 1},
	}
	
	for _, offset := range offsets {
		drawText(img, text, x+offset.dx, y+offset.dy, color.RGBA{0, 0, 0, 200})
	}
	
	// 绘制白色文字
	drawText(img, text, x, y, color.RGBA{255, 255, 255, 255})
	
	// 在右下角绘制一个小的 °C 符号
	drawSmallDegree(img, width, height)
}

// drawSmallDegree 在右下角绘制小的度数符号
func drawSmallDegree(img *image.RGBA, width, height int) {
	// 绘制一个小圆圈代表度数符号
	cx, cy := width-6, height-10
	radius := 2
	
	for y := cy - radius; y <= cy + radius; y++ {
		for x := cx - radius; x <= cx + radius; x++ {
			dx := x - cx
			dy := y - cy
			if dx*dx+dy*dy <= radius*radius {
				if dx*dx+dy*dy <= (radius-1)*(radius-1) {
					// 空心圆
					continue
				}
				img.Set(x, y, color.RGBA{255, 255, 255, 255})
			}
		}
	}
}

// drawText 在图像上绘制文字
func drawText(img *image.RGBA, text string, x, y int, col color.Color) {
	point := fixed.Point26_6{
		X: fixed.I(x),
		Y: fixed.I(y),
	}

	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: basicfont.Face7x13,
		Dot:  point,
	}
	d.DrawString(text)
}
