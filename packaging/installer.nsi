Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
Name "ArrozTex 0.1.0"
OutFile "..\dist\ArrozTex-0.1.0-Windows-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\ArrozTex"
RequestExecutionLevel user
SetCompressor /SOLID lzma
Icon "ArrozTex.ico"
UninstallIcon "ArrozTex.ico"
VIProductVersion "0.1.0.0"
VIAddVersionKey "ProductName" "ArrozTex"
VIAddVersionKey "FileDescription" "ArrozTex · Instalador de escritorio"
VIAddVersionKey "FileVersion" "0.1.0"
VIAddVersionKey "LegalCopyright" "ArrozTex contributors"
!define MUI_WELCOMEPAGE_TITLE "Instalar ArrozTex"
!define MUI_WELCOMEPAGE_TEXT "Revisión local de privacidad para Windows 10 y 11 de 64 bits. Requiere Microsoft Edge WebView2 Runtime.$\r$\n$\r$\nSe instalará para tu usuario en $INSTDIR. No se instalarán servicios, certificados, extensiones ni Docker.$\r$\n$\r$\nCierra la aplicación antes de actualizarla."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\ArrozTex.exe"
!define MUI_FINISHPAGE_RUN_NOTCHECKED
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"
Function .onInit
 ${IfNot} ${RunningX64}
 MessageBox MB_OK "Se requiere Windows de 64 bits."
 Abort
 ${EndIf}
FunctionEnd
Section
 SetShellVarContext current
 SetOutPath "$INSTDIR"
 File "..\dist\ArrozTex.exe"
 File "..\AVISOS.txt"
 File "..\README.md"
 File "..\LICENSE"
 WriteUninstaller "$INSTDIR\Desinstalar.exe"
 CreateShortcut "$SMPROGRAMS\ArrozTex.lnk" "$INSTDIR\ArrozTex.exe"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ArrozTex" "DisplayName" "ArrozTex"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ArrozTex" "DisplayIcon" "$INSTDIR\ArrozTex.exe"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ArrozTex" "DisplayVersion" "0.1.0"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ArrozTex" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
SectionEnd
Section "Uninstall"
 SetShellVarContext current
 Delete "$SMPROGRAMS\ArrozTex.lnk"
 Delete "$INSTDIR\ArrozTex.exe"
 Delete "$INSTDIR\AVISOS.txt"
 Delete "$INSTDIR\README.md"
 Delete "$INSTDIR\LICENSE"
 Delete "$INSTDIR\Desinstalar.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ArrozTex"
SectionEnd
