// +build windows

package main

import (
	"os/exec"
	"syscall"
)

// hideWindow 隐藏命令执行窗口（Windows 特定）
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}
