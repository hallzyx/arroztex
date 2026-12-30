package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const keystoreAvailable = true

const (
	credGeneric      = 1
	credLocalMachine = 2
	notFound         = syscall.Errno(1168)
)

var (
	advapi32   = syscall.NewLazyDLL("advapi32.dll")
	credWrite  = advapi32.NewProc("CredWriteW")
	credRead   = advapi32.NewProc("CredReadW")
	credDelete = advapi32.NewProc("CredDeleteW")
	credFree   = advapi32.NewProc("CredFree")
)

type credential struct {
	Flags, Type        uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

func keystoreSave(name string, blob []byte) error {
	target, e := syscall.UTF16PtrFromString(name)
	if e != nil || len(blob) == 0 {
		return errKeystore
	}
	c := credential{Type: credGeneric, TargetName: target, CredentialBlobSize: uint32(len(blob)), CredentialBlob: &blob[0], Persist: credLocalMachine}
	if ok, _, _ := credWrite.Call(uintptr(unsafe.Pointer(&c)), 0); ok == 0 {
		return errKeystore
	}
	return nil
}

func keystoreLoad(name string) ([]byte, error) {
	target, e := syscall.UTF16PtrFromString(name)
	if e != nil {
		return nil, errKeystore
	}
	var c *credential
	if ok, _, _ := credRead.Call(uintptr(unsafe.Pointer(target)), credGeneric, 0, uintptr(unsafe.Pointer(&c))); ok == 0 {
		return nil, errKeystore
	}
	defer credFree.Call(uintptr(unsafe.Pointer(c)))
	return append([]byte{}, unsafe.Slice(c.CredentialBlob, c.CredentialBlobSize)...), nil
}

func keystoreDelete(name string) error {
	target, e := syscall.UTF16PtrFromString(name)
	if e != nil {
		return errKeystore
	}
	if ok, _, err := credDelete.Call(uintptr(unsafe.Pointer(target)), credGeneric, 0); ok == 0 && err != notFound {
		return errKeystore
	}
	return nil
}

// VoiceRequested reports whether the installer was asked to add the voice model.
func (a *App) VoiceRequested() bool {
	k, e := registry.OpenKey(registry.CURRENT_USER, `Software\ArrozTex`, registry.QUERY_VALUE)
	if e != nil {
		return false
	}
	defer k.Close()
	v, _, e := k.GetIntegerValue("OfferVoice")
	return e == nil && v == 1
}

func (a *App) ClearVoiceRequest() {
	if k, e := registry.OpenKey(registry.CURRENT_USER, `Software\ArrozTex`, registry.SET_VALUE); e == nil {
		defer k.Close()
		k.DeleteValue("OfferVoice")
	}
}
