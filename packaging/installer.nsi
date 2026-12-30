Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
!define VER "1.4.0"
!define REG "Software\Microsoft\Windows\CurrentVersion\Uninstall\ArrozTex"
Name "ArrozTex ${VER}"
!ifdef SIGNER
 OutFile "..\dist\ArrozTex-${VER}-pending.exe"
 !uninstfinalize 'signtool.exe sign /sha1 ${SIGNER} /fd SHA256 /tr http://timestamp.digicert.com /td SHA256 /d ArrozTex "%1"' = 0
!else
 OutFile "..\dist\ArrozTex-${VER}-Windows-x64-unsigned.exe"
!endif
InstallDir "$LOCALAPPDATA\Programs\ArrozTex"
RequestExecutionLevel user
SetCompressor /SOLID lzma
!define MUI_ICON "ArrozTex.ico"
!define MUI_UNICON "ArrozTex.ico"
VIProductVersion "${VER}.0"
VIAddVersionKey /LANG=1033 "ProductName" "ArrozTex"
VIAddVersionKey /LANG=1033 "CompanyName" "ArrozTek"
VIAddVersionKey /LANG=1033 "FileDescription" "ArrozTex Desktop Installer"
VIAddVersionKey /LANG=1033 "FileVersion" "${VER}"
VIAddVersionKey /LANG=1033 "LegalCopyright" "Copyright 2026 ArrozTek and ArrozTex contributors"
!define MUI_LANGDLL_REGISTRY_ROOT HKCU
!define MUI_LANGDLL_REGISTRY_KEY "Software\ArrozTex"
!define MUI_LANGDLL_REGISTRY_VALUENAME "InstallerLanguage"
!define MUI_LANGDLL_ALWAYSSHOW
!define MUI_WELCOMEPAGE_TITLE "$(WelcomeTitle)"
!define MUI_WELCOMEPAGE_TEXT "$(WelcomeText)"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\ArrozTex.exe"
!define MUI_FINISHPAGE_RUN_NOTCHECKED
; The installer downloads nothing. The app offers the model, with progress and consent.
!define MUI_FINISHPAGE_SHOWREADME ""
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!define MUI_FINISHPAGE_SHOWREADME_TEXT "$(VoiceOption)"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION OfferVoice
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Spanish"
LangString WelcomeTitle ${LANG_ENGLISH} "Install ArrozTex"
LangString WelcomeTitle ${LANG_SPANISH} "Instalar ArrozTex"
LangString WelcomeText ${LANG_ENGLISH} "Local privacy review by ArrozTek for Windows 10 and 11 x64. Requires Microsoft Edge WebView2 Runtime.$\r$\n$\r$\nInstalls for your account in $INSTDIR. No services, certificates, extensions or Docker are installed.$\r$\n$\r$\nClose ArrozTex before updating."
LangString WelcomeText ${LANG_SPANISH} "Revisión local de privacidad por ArrozTek para Windows 10 y 11 x64. Requiere Microsoft Edge WebView2 Runtime.$\r$\n$\r$\nSe instalará para tu usuario en $INSTDIR. No se instalarán servicios, certificados, extensiones ni Docker.$\r$\n$\r$\nCierra ArrozTex antes de actualizar."
LangString VoiceOption ${LANG_ENGLISH} "Offer the local voice model when ArrozTex opens (528 MB)"
LangString VoiceOption ${LANG_SPANISH} "Ofrecer el modelo de voz local al abrir ArrozTex (528 MB)"
LangString X64Only ${LANG_ENGLISH} "64-bit Windows is required."
LangString X64Only ${LANG_SPANISH} "Se requiere Windows de 64 bits."
Function OfferVoice
 WriteRegDWORD HKCU "Software\ArrozTex" "OfferVoice" 1
FunctionEnd
Function .onInit
 IfSilent skipLanguage
 !insertmacro MUI_LANGDLL_DISPLAY
 skipLanguage:
 ${IfNot} ${RunningX64}
 MessageBox MB_OK "$(X64Only)"
 Abort
 ${EndIf}
FunctionEnd
Function un.onInit
 !insertmacro MUI_UNGETLANGUAGE
FunctionEnd
Section
 SetShellVarContext current
 SetOutPath "$INSTDIR"
 File "..\dist\ArrozTex.exe"
 File /nonfatal "..\dist\transcribe-cli.exe"
 File "..\AVISOS.txt"
 File "..\README.md"
 File "..\LICENSE"
 WriteUninstaller "$INSTDIR\Desinstalar.exe"
 CreateShortcut "$SMPROGRAMS\ArrozTex.lnk" "$INSTDIR\ArrozTex.exe"
 WriteRegStr HKCU "${REG}" "DisplayName" "ArrozTex"
 WriteRegStr HKCU "${REG}" "Publisher" "ArrozTek"
 WriteRegStr HKCU "${REG}" "DisplayIcon" "$INSTDIR\ArrozTex.exe"
 WriteRegStr HKCU "${REG}" "DisplayVersion" "${VER}"
 WriteRegStr HKCU "${REG}" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
SectionEnd
Section "Uninstall"
 SetShellVarContext current
 Delete "$SMPROGRAMS\ArrozTex.lnk"
 Delete "$INSTDIR\ArrozTex.exe"
 Delete "$INSTDIR\transcribe-cli.exe"
 Delete "$INSTDIR\AVISOS.txt"
 Delete "$INSTDIR\README.md"
 Delete "$INSTDIR\LICENSE"
 Delete "$INSTDIR\Desinstalar.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${REG}"
 DeleteRegValue HKCU "Software\ArrozTex" "OfferVoice"
 ; Forget the provider key, if the person asked ArrozTex to remember it.
 nsExec::Exec 'cmdkey /delete:ArrozTex/provider'
 Pop $0
 DeleteRegValue HKCU "Software\ArrozTex" "InstallerLanguage"
 DeleteRegKey /ifempty HKCU "Software\ArrozTex"
SectionEnd
