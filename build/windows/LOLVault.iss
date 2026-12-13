#define MyAppName "LOLVault"
#define MyAppVersion "0.6.0"
#define MyAppPublisher "LOLVault contributors"
#define MyAppExeName "LOLVault.exe"

[Setup]
AppId={{B7E3B1C4-5A2D-4E8F-9C61-2F0A8D4B7C31}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppComments=英雄联盟设置快照工具（非官方）
; The install directory keeps its pre-rename name so an in-place upgrade of
; LoadoutVault lands in the same folder (Inno reuses the previous app dir).
DefaultDirName={localappdata}\Programs\LoadoutVault
DefaultGroupName={#MyAppName}
UsePreviousGroup=no
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
OutputDir=..\..\dist
OutputBaseFilename=LOLVault-{#MyAppVersion}-Setup
SetupIconFile=icon.ico
UninstallDisplayIcon={app}\{#MyAppExeName}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
CloseApplications=yes
RestartApplications=no
VersionInfoVersion=0.6.0.0
VersionInfoProductName={#MyAppName}
VersionInfoProductVersion={#MyAppVersion}
VersionInfoDescription={#MyAppName} 安装程序
VersionInfoOriginalFileName=LOLVault-{#MyAppVersion}-Setup.exe

[Languages]
Name: "chinesesimplified"; MessagesFile: "{#SourcePath}\ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加任务："; Flags: unchecked

[InstallDelete]
; Remove the pre-rename executable from the shared install directory.
Type: files; Name: "{app}\LoadoutVault.exe"
; The upgrade uses a new Start Menu group (UsePreviousGroup=no); remove the
; old shortcuts so they cannot point at the deleted exe. The old group is left
; as an empty folder, which Windows does not show.
Type: files; Name: "{userprograms}\LoadoutVault\LoadoutVault.lnk"
Type: files; Name: "{userprograms}\LoadoutVault\使用说明.lnk"
Type: files; Name: "{autodesktop}\LoadoutVault.lnk"

[Files]
Source: "..\..\LOLVault.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\docs\使用说明.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{group}\使用说明"; Filename: "{app}\使用说明.txt"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "运行 {#MyAppName}"; Flags: nowait postinstall

[Code]
function HasWebView2(): Boolean;
var
  Version: String;
begin
  Result :=
    (RegQueryStringValue(HKLM, 'SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}', 'pv', Version) and (Version <> '')) or
    (RegQueryStringValue(HKCU, 'Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}', 'pv', Version) and (Version <> ''));
end;

procedure InitializeWizard();
begin
  if not HasWebView2() then
  begin
    MsgBox('未检测到 Microsoft Edge WebView2 运行时。' + #13#10 +
           'LOLVault 需要它才能显示界面，请先安装：' + #13#10 +
           'https://go.microsoft.com/fwlink/p/?LinkId=2124703', mbError, MB_OK);
    Abort;
  end;
end;
