#define MyAppName "Grace"
#define MyAppPublisher "kavishshahh"
#define MyAppURL "https://github.com/kavishshahh/grace-git"
#define MyAppExeName "grace.exe"

[Setup]
AppId={{2A6E23AB-664C-4F21-A20E-97E5E240B755}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
AppUpdatesURL={#MyAppURL}
DefaultDirName={localappdata}\Programs\Grace
DefaultGroupName=Grace
DisableProgramGroupPage=yes
LicenseFile=..\..\LICENSE
OutputDir={#OutputDir}
OutputBaseFilename={#OutputBaseFilename}
Compression=lzma
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
ArchitecturesAllowed={#InstallerArch}
ArchitecturesInstallIn64BitMode=x64compatible
UninstallDisplayIcon={app}\{#MyAppExeName}

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Files]
Source: "{#BinaryPath}"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion
Source: "..\..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Grace"; Filename: "{app}\{#MyAppExeName}"
Name: "{group}\Uninstall Grace"; Filename: "{uninstallexe}"

[Run]
Filename: "{cmd}"; Parameters: "/K ""{app}\{#MyAppExeName} --help"""; Description: "Open Grace help"; Flags: postinstall skipifsilent nowait unchecked

[Code]
const
  EnvKey = 'Environment';

function NormalizePath(Value: string): string;
begin
  Result := Lowercase(RemoveBackslashUnlessRoot(Value));
end;

function PathContains(ExistingPath: string; InstallPath: string): Boolean;
var
  Part: string;
  Remaining: string;
  SemiPos: Integer;
begin
  Result := False;
  Remaining := ExistingPath;
  InstallPath := NormalizePath(InstallPath);

  while Remaining <> '' do
  begin
    SemiPos := Pos(';', Remaining);
    if SemiPos > 0 then
    begin
      Part := Copy(Remaining, 1, SemiPos - 1);
      Delete(Remaining, 1, SemiPos);
    end
    else
    begin
      Part := Remaining;
      Remaining := '';
    end;

    if NormalizePath(Part) = InstallPath then
    begin
      Result := True;
      Exit;
    end;
  end;
end;

procedure AddGraceToUserPath();
var
  ExistingPath: string;
  InstallPath: string;
  NewPath: string;
begin
  InstallPath := ExpandConstant('{app}');
  if not RegQueryStringValue(HKEY_CURRENT_USER, EnvKey, 'Path', ExistingPath) then
    ExistingPath := '';

  if PathContains(ExistingPath, InstallPath) then
    Exit;

  if ExistingPath = '' then
    NewPath := InstallPath
  else
    NewPath := ExistingPath + ';' + InstallPath;

  RegWriteExpandStringValue(HKEY_CURRENT_USER, EnvKey, 'Path', NewPath);
end;

procedure RemoveGraceFromUserPath();
var
  ExistingPath: string;
  InstallPath: string;
  Part: string;
  Remaining: string;
  NewPath: string;
  SemiPos: Integer;
begin
  InstallPath := NormalizePath(ExpandConstant('{app}'));
  if not RegQueryStringValue(HKEY_CURRENT_USER, EnvKey, 'Path', ExistingPath) then
    Exit;

  Remaining := ExistingPath;
  NewPath := '';

  while Remaining <> '' do
  begin
    SemiPos := Pos(';', Remaining);
    if SemiPos > 0 then
    begin
      Part := Copy(Remaining, 1, SemiPos - 1);
      Delete(Remaining, 1, SemiPos);
    end
    else
    begin
      Part := Remaining;
      Remaining := '';
    end;

    if (Part <> '') and (NormalizePath(Part) <> InstallPath) then
    begin
      if NewPath = '' then
        NewPath := Part
      else
        NewPath := NewPath + ';' + Part;
    end;
  end;

  RegWriteExpandStringValue(HKEY_CURRENT_USER, EnvKey, 'Path', NewPath);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
    AddGraceToUserPath();
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usPostUninstall then
    RemoveGraceFromUserPath();
end;
