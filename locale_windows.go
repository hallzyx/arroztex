package main

import "syscall"

func (a *App) Language() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if id&0x3ff == 10 {
		return "es"
	}
	if id == 0 {
		return ""
	}
	return "en"
}
