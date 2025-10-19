package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

// generateICOFile 生成标准的 ICO 格式文件
func generateICOFile() []byte {
	// 创建 32x32 的图标
	size := 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// 绘制温度计图标
	drawThermometerIcon(img, size)

	// 将图像转换为 PNG
	var pngBuf bytes.Buffer
	png.Encode(&pngBuf, img)
	pngData := pngBuf.Bytes()

	// 构建 ICO 文件格式
	var buf bytes.Buffer

	// ICO 文件头
	binary.Write(&buf, binary.LittleEndian, uint16(0))      // 保留字段
	binary.Write(&buf, binary.LittleEndian, uint16(1))      // 图标类型 (1=ICO)
	binary.Write(&buf, binary.LittleEndian, uint16(1))      // 图标数量

	// 图标目录条目
	buf.WriteByte(byte(size))                                 // 宽度
	buf.WriteByte(byte(size))                                 // 高度
	buf.WriteByte(0)                                          // 颜色数
	buf.WriteByte(0)                                          // 保留
	binary.Write(&buf, binary.LittleEndian, uint16(1))        // 颜色平面
	binary.Write(&buf, binary.LittleEndian, uint16(32))       // 位深度
	binary.Write(&buf, binary.LittleEndian, uint32(len(pngData))) // PNG 数据大小
	binary.Write(&buf, binary.LittleEndian, uint32(22))       // PNG 数据偏移

	// 写入 PNG 数据
	buf.Write(pngData)

	return buf.Bytes()
}

// drawThermometerIcon 绘制温度计图标
func drawThermometerIcon(img *image.RGBA, size int) {
	// 背景透明
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 0})
		}
	}

	// 定义颜色
	red := color.RGBA{220, 50, 50, 255}
	white := color.RGBA{255, 255, 255, 255}
	gray := color.RGBA{100, 100, 100, 255}

	// 绘制温度计主体（垂直管）
	tubeX := size / 2
	tubeWidth := size / 6
	tubeTop := size / 5
	tubeBottom := size * 3 / 4

	// 温度计玻璃管（灰色边框）
	for y := tubeTop; y < tubeBottom; y++ {
		for x := tubeX - tubeWidth/2; x <= tubeX + tubeWidth/2; x++ {
			if x == tubeX-tubeWidth/2 || x == tubeX+tubeWidth/2 {
				img.Set(x, y, gray)
			}
		}
	}

	// 温度计顶部（圆形）
	for y := tubeTop - 2; y <= tubeTop + 2; y++ {
		for x := tubeX - tubeWidth/2; x <= tubeX + tubeWidth/2; x++ {
			dx := x - tubeX
			dy := y - tubeTop
			if dx*dx+dy*dy <= (tubeWidth/2)*(tubeWidth/2) {
				img.Set(x, y, gray)
			}
		}
	}

	// 温度计底部（球形，红色）
	bulbRadius := size / 5
	bulbY := size * 4 / 5
	for y := bulbY - bulbRadius; y <= bulbY + bulbRadius; y++ {
		for x := tubeX - bulbRadius; x <= tubeX + bulbRadius; x++ {
			dx := x - tubeX
			dy := y - bulbY
			dist := dx*dx + dy*dy
			if dist <= bulbRadius*bulbRadius {
				if dist <= (bulbRadius-1)*(bulbRadius-1) {
					img.Set(x, y, red) // 红色液体
				} else {
					img.Set(x, y, gray) // 边框
				}
			}
		}
	}

	// 温度计中间的红色液柱
	liquidTop := tubeTop + size/8
	for y := liquidTop; y < tubeBottom; y++ {
		for x := tubeX - tubeWidth/2 + 1; x < tubeX + tubeWidth/2; x++ {
			img.Set(x, y, red)
		}
	}

	// 绘制刻度线（白色小横线）
	for i := 0; i < 3; i++ {
		markY := tubeTop + size/6 + i*size/8
		for x := tubeX + tubeWidth/2 + 2; x <= tubeX + tubeWidth/2 + 4; x++ {
			img.Set(x, markY, white)
		}
	}
}
