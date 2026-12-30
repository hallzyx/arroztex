//go:build !windows

package main

const keystoreAvailable = false

func keystoreSave(string, []byte) error   { return errKeystore }
func keystoreLoad(string) ([]byte, error) { return nil, errKeystore }
func keystoreDelete(string) error         { return nil }

// VoiceRequested reports a choice made in the Windows installer.
func (a *App) VoiceRequested() bool { return false }
func (a *App) ClearVoiceRequest()   {}
