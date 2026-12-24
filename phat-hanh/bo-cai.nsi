; Bộ cài kiểu Tiếp theo, Hoàn tất. dong-goi.sh gọi: makensis -DSO=3.14.0 -DNGUON=<thư mục có KhaoThi.exe> -DRA=<file ra>
; Cài riêng cho người đang đăng nhập nên không cần quyền quản trị, và chương trình ghi được file cạnh nó.
; Dữ liệu ca thi nằm ở %LOCALAPPDATA%\KhaoThi\KhaoThi-DuLieu: cài đè hay gỡ đều không đụng tới.
Unicode true
SetCompressor /SOLID lzma
ManifestDPIAware true
RequestExecutionLevel user
!include MUI2.nsh
!include LogicLib.nsh
!include WinVer.nsh
!include x64.nsh
!include FileFunc.nsh

!define TEN "Khảo Thí Số EDU"
!define TEN_CU "Khảo Thí"
!define GO_BO "Software\Microsoft\Windows\CurrentVersion\Uninstall\KhaoThi"
Name "${TEN}"
OutFile "${RA}"
InstallDir "$LOCALAPPDATA\Programs\KhaoThi"
InstallDirRegKey HKCU "Software\KhaoThi" "ThuMuc"
BrandingText "${TEN} ${SO}"
MiscButtonText "< Quay lại" "Tiếp theo >" "Hủy" "Đóng"
InstallButtonText "Cài đặt"
UninstallButtonText "Gỡ"
ShowInstDetails nevershow
ShowUninstDetails nevershow
SpaceTexts none

!define MUI_ICON "bieu-tuong\khao-thi.ico"
!define MUI_UNICON "bieu-tuong\khao-thi.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "bieu-tuong\ben-trai.bmp"
!define MUI_WELCOMEFINISHPAGE_BITMAP_STRETCH AspectFitHeight
!define MUI_ABORTWARNING
!define MUI_ABORTWARNING_TEXT "Chưa cài xong. Thoát bộ cài?"

!define MUI_WELCOMEPAGE_TITLE "Cài đặt ${TEN} ${SO}"
!define MUI_WELCOMEPAGE_TEXT "Máy này sẽ làm máy chủ thi: phát đề, thu bài và chấm điểm. Máy học sinh không phải cài gì.$\r$\n$\r$\nMáy này đã có bản cũ, tên ${TEN_CU}, thì cứ cài đè. Ca thi, đề, bài làm và điểm giữ nguyên.$\r$\n$\r$\nBấm Tiếp theo để bắt đầu."
!insertmacro MUI_PAGE_WELCOME

!define MUI_PAGE_HEADER_TEXT "Chọn nơi cài"
!define MUI_PAGE_HEADER_SUBTEXT "Để nguyên nếu không cần đổi."
!define MUI_DIRECTORYPAGE_TEXT_TOP "Chương trình được cài vào thư mục dưới đây. Biểu tượng ${TEN} sẽ có ngoài màn hình và trong menu Start."
!define MUI_DIRECTORYPAGE_TEXT_DESTINATION "Thư mục cài"
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE KiemTraNoiCai
!insertmacro MUI_PAGE_DIRECTORY

!define MUI_PAGE_HEADER_TEXT "Đang cài"
!define MUI_PAGE_HEADER_SUBTEXT "Chỉ mất vài giây."
!define MUI_INSTFILESPAGE_FINISHHEADER_TEXT "Đã cài xong"
!define MUI_INSTFILESPAGE_FINISHHEADER_SUBTEXT " "
!define MUI_INSTFILESPAGE_ABORTHEADER_TEXT "Chưa cài được"
!define MUI_INSTFILESPAGE_ABORTHEADER_SUBTEXT " "
!insertmacro MUI_PAGE_INSTFILES

; Ô tường lửa đứng trước và chạy trước, để lúc chương trình mở lên Windows không phải hỏi thêm.
!define MUI_FINISHPAGE_TITLE "Đã cài xong ${TEN}"
!define MUI_FINISHPAGE_TEXT "Lần sau mở bằng biểu tượng ${TEN} ngoài màn hình. Khi chương trình chạy có một cửa sổ đen: giữ nó mở suốt buổi thi, đóng cửa sổ là tắt máy chủ."
!define MUI_FINISHPAGE_BUTTON "Hoàn tất"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Cho máy học sinh kết nối vào (Windows hỏi thì bấm Yes)"
!define MUI_FINISHPAGE_RUN_FUNCTION MoTuongLua
!define MUI_FINISHPAGE_SHOWREADME ""
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Mở ${TEN} ngay"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION MoChuongTrinh
!define MUI_FINISHPAGE_NOREBOOTSUPPORT
!insertmacro MUI_PAGE_FINISH

!define MUI_PAGE_HEADER_TEXT "Gỡ ${TEN}"
!define MUI_PAGE_HEADER_SUBTEXT "Chỉ gỡ chương trình, dữ liệu ca thi được giữ lại."
!define MUI_UNCONFIRMPAGE_TEXT_TOP "Đề, bài làm và điểm vẫn nằm trong thư mục KhaoThi-DuLieu của máy này. Cài lại là thấy đủ. Bấm Gỡ để tiếp tục."
!define MUI_UNCONFIRMPAGE_TEXT_LOCATION "Gỡ khỏi"
!insertmacro MUI_UNPAGE_CONFIRM
!define MUI_PAGE_HEADER_TEXT "Đang gỡ"
!define MUI_PAGE_HEADER_SUBTEXT " "
!define MUI_INSTFILESPAGE_FINISHHEADER_TEXT "Đã gỡ xong"
!define MUI_INSTFILESPAGE_FINISHHEADER_SUBTEXT "Dữ liệu ca thi vẫn được giữ lại trên máy."
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Vietnamese"

VIProductVersion "${SO}.0"
VIAddVersionKey /LANG=${LANG_VIETNAMESE} "ProductName" "${TEN}"
VIAddVersionKey /LANG=${LANG_VIETNAMESE} "FileDescription" "Bộ cài ${TEN}"
VIAddVersionKey /LANG=${LANG_VIETNAMESE} "CompanyName" "thiebithocsovn"
VIAddVersionKey /LANG=${LANG_VIETNAMESE} "LegalCopyright" ""
VIAddVersionKey /LANG=${LANG_VIETNAMESE} "FileVersion" "${SO}"
VIAddVersionKey /LANG=${LANG_VIETNAMESE} "ProductVersion" "${SO}"

; DangMo đặt $0 = 1 khi một file đang bị chương trình Khảo Thí Số EDU giữ.
!macro XemDangMo TEP
  ${If} ${FileExists} "${TEP}"
    ClearErrors
    FileOpen $1 "${TEP}" a
    ${If} ${Errors}
      StrCpy $0 1
    ${Else}
      FileClose $1
    ${EndIf}
  ${EndIf}
!macroend
!macro ChoTat UN
Function ${UN}ChoTat ; không tự tắt hộ, vì có thể đang có ca thi
  lai:
    StrCpy $0 0
    !insertmacro XemDangMo "$INSTDIR\KhaoThi.exe"
    !insertmacro XemDangMo "$INSTDIR\KhaoThi-DuLieu\dang-chay.khoa"
    !insertmacro XemDangMo "$LOCALAPPDATA\KhaoThi\KhaoThi-DuLieu\dang-chay.khoa"
    ${If} $0 = 1
      MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "${TEN} đang chạy trên máy này.$\r$\n$\r$\nNếu đang có ca thi thì đợi thi xong. Đóng cửa sổ đen của chương trình rồi bấm Thử lại (Retry)." /SD IDCANCEL IDRETRY lai
    ${EndIf}
FunctionEnd
!macroend
!insertmacro ChoTat ""
!insertmacro ChoTat "un."

Function .onInit
  ${IfNot} ${RunningX64}
  ${OrIfNot} ${AtLeastWin10}
    MessageBox MB_OK|MB_ICONSTOP "${TEN} cần Windows 10 hoặc 11, bản 64 bit. Hãy cài trên máy khác." /SD IDOK
    Abort
  ${EndIf}
FunctionEnd

Function KiemTraNoiCai
  ClearErrors
  CreateDirectory "$INSTDIR"
  FileOpen $1 "$INSTDIR\thu-ghi.tmp" w
  ${If} ${Errors}
    MessageBox MB_OK|MB_ICONEXCLAMATION "Không ghi được vào thư mục này. Chọn thư mục khác, hoặc để nguyên thư mục có sẵn."
    Abort
  ${EndIf}
  FileClose $1
  Delete "$INSTDIR\thu-ghi.tmp"
  Call ChoTat
  ${If} $0 = 1
    Abort
  ${EndIf}
FunctionEnd

Section
  ${If} ${Silent}
    Call ChoTat
    ${If} $0 = 1
      SetErrorLevel 2
      Abort
    ${EndIf}
  ${EndIf}
  SetOutPath "$INSTDIR"
  SetOverwrite try
  ClearErrors
  File "${NGUON}\KhaoThi.exe"
  ${If} ${Errors}
    MessageBox MB_OK|MB_ICONSTOP "Không chép được KhaoThi.exe vào $INSTDIR. Phần mềm diệt virus có thể đang chặn." /SD IDOK
    SetErrorLevel 2
    Abort
  ${EndIf}
  ; Không đặt tên HUONG-DAN.txt: chương trình coi tên đó là bản giải nén từ .zip và cất dữ liệu cạnh nó.
  File "/oname=Huong-dan-su-dung.txt" "${NGUON}\HUONG-DAN.txt"
  WriteUninstaller "$INSTDIR\Go-cai-dat.exe"
  ; Bản 3.16.1 trở về trước mang tên cũ: bỏ biểu tượng cũ để không còn hai cái cùng mở một chương trình.
  Delete "$DESKTOP\${TEN_CU}.lnk"
  Delete "$SMPROGRAMS\${TEN_CU}\${TEN_CU}.lnk"
  Delete "$SMPROGRAMS\${TEN_CU}\Hướng dẫn sử dụng.lnk"
  Delete "$SMPROGRAMS\${TEN_CU}\Gỡ ${TEN_CU}.lnk"
  RMDir "$SMPROGRAMS\${TEN_CU}"
  CreateShortCut "$DESKTOP\${TEN}.lnk" "$INSTDIR\KhaoThi.exe" "" "$INSTDIR\KhaoThi.exe" 0
  CreateDirectory "$SMPROGRAMS\${TEN}"
  CreateShortCut "$SMPROGRAMS\${TEN}\${TEN}.lnk" "$INSTDIR\KhaoThi.exe" "" "$INSTDIR\KhaoThi.exe" 0
  CreateShortCut "$SMPROGRAMS\${TEN}\Hướng dẫn sử dụng.lnk" "$INSTDIR\Huong-dan-su-dung.txt"
  CreateShortCut "$SMPROGRAMS\${TEN}\Gỡ ${TEN}.lnk" "$INSTDIR\Go-cai-dat.exe"
  WriteRegStr HKCU "Software\KhaoThi" "ThuMuc" "$INSTDIR"
  WriteRegStr HKCU "${GO_BO}" "DisplayName" "${TEN}"
  WriteRegStr HKCU "${GO_BO}" "DisplayVersion" "${SO}"
  WriteRegStr HKCU "${GO_BO}" "Publisher" "thiebithocsovn"
  WriteRegStr HKCU "${GO_BO}" "DisplayIcon" "$INSTDIR\KhaoThi.exe"
  WriteRegStr HKCU "${GO_BO}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${GO_BO}" "UninstallString" '"$INSTDIR\Go-cai-dat.exe"'
  WriteRegStr HKCU "${GO_BO}" "QuietUninstallString" '"$INSTDIR\Go-cai-dat.exe" /S'
  WriteRegDWORD HKCU "${GO_BO}" "NoModify" 1
  WriteRegDWORD HKCU "${GO_BO}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/M=KhaoThi.exe /S=0K /G=0" $0 $1 $2
  WriteRegDWORD HKCU "${GO_BO}" "EstimatedSize" "$0"
  ${RefreshShellIcons}
SectionEnd

Function MoTuongLua
  ExecShellWait "runas" "$INSTDIR\KhaoThi.exe" "-mo-tuong-lua" SW_HIDE
FunctionEnd

Function MoChuongTrinh
  SetOutPath "$INSTDIR"
  Exec '"$INSTDIR\KhaoThi.exe"'
FunctionEnd

Section "Uninstall"
  Call un.ChoTat
  ${If} $0 = 1
    SetErrorLevel 2
    Abort
  ${EndIf}
  ; Chỉ xóa đúng những file bộ cài đã đặt. Thư mục còn dữ liệu thì RMDir không xóa.
  Delete "$INSTDIR\KhaoThi.exe"
  Delete "$INSTDIR\Huong-dan-su-dung.txt"
  Delete "$INSTDIR\Cong-hoc-sinh.url"
  Delete "$INSTDIR\Go-cai-dat.exe"
  SetOutPath "$TEMP"
  RMDir "$INSTDIR"
  Delete "$DESKTOP\${TEN}.lnk"
  Delete "$SMPROGRAMS\${TEN}\${TEN}.lnk"
  Delete "$SMPROGRAMS\${TEN}\Hướng dẫn sử dụng.lnk"
  Delete "$SMPROGRAMS\${TEN}\Gỡ ${TEN}.lnk"
  RMDir "$SMPROGRAMS\${TEN}"
  DeleteRegKey HKCU "${GO_BO}"
  DeleteRegKey HKCU "Software\KhaoThi"
SectionEnd
