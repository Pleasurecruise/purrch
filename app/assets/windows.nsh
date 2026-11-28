; Purrch's own steps for the Windows installer (windows.installerInclude).
; Uninstalling removes Purrch's hooks from the user's AI agent config files
; first, so nothing is left behind (docs/ARCHITECTURE.md, Hook Install And
; Cleanup).
!macro customUnInstall
  ExecWait '"$INSTDIR\Purrch.exe" hooks remove'
!macroend
