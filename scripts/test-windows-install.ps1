# End-to-end check of the Windows installer and service, run by the
# windows-service job in ci.yml on an elevated windows-latest runner.
#
#   scripts/test-windows-install.ps1 -ZipDir <dir laid out like the release zip> [-Shell pwsh]
#
# Fails on the first broken assertion or non-zero exit.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$ZipDir,
    # The shell install.ps1 runs under: Windows PowerShell 5.1, the one every
    # operator has, or PowerShell 7, whose .NET lacks some 5.1 APIs.
    [ValidateSet("powershell.exe", "pwsh")][string]$Shell = "powershell.exe"
)

$ErrorActionPreference = "Stop"

$Installer = Join-Path $ZipDir "install.ps1"
# Resolved up front, so a runner without the chosen shell fails before any step.
$ShellPath = (Get-Command $Shell).Source
$InstallDir = Join-Path $env:ProgramFiles "Trellis"
$Daemon = Join-Path $InstallDir "trellisd.exe"
$DataRoot = Join-Path $env:ProgramData "Trellis"
$DataDir = Join-Path $DataRoot "data"
$LogFile = Join-Path $DataRoot "logs\trellisd.log"
$Url = "https://127.0.0.1:8446"

function Assert-That([bool]$Condition, [string]$Message) {
    if (-not $Condition) { throw "ASSERTION FAILED: $Message" }
    Write-Host "ok: $Message"
}

function Invoke-Installer([string[]]$Arguments) {
    & $ShellPath -NoProfile -ExecutionPolicy Bypass -File $Installer @Arguments | Out-Host
    return $LASTEXITCODE
}

function Show-ServiceLog {
    if (Test-Path $LogFile) { Get-Content $LogFile -Tail 50 }
    Get-WinEvent -FilterHashtable @{ LogName = "System"; ProviderName = "Service Control Manager" } -MaxEvents 5 -ErrorAction SilentlyContinue |
        Format-List TimeCreated, Message
}

function Wait-Session([string]$After) {
    $Session = $null
    for ($i = 0; $i -lt 30 -and $null -eq $Session; $i++) {
        try {
            $Session = Invoke-RestMethod -Uri "$Url/api/v1/auth/session" -TimeoutSec 2 -SkipCertificateCheck
        } catch {
            Start-Sleep -Seconds 1
        }
    }
    if ($null -eq $Session) { Show-ServiceLog; throw "$Url/api/v1/auth/session never answered $After" }
    return $Session
}

function Assert-TwoAce([string]$Path) {
    $Allowed = @("NT AUTHORITY\SYSTEM", "BUILTIN\Administrators")
    $Acl = Get-Acl -LiteralPath $Path
    Assert-That ($Acl.Owner -eq "BUILTIN\Administrators") "$Path is owned by Administrators (got $($Acl.Owner))"
    Assert-That ($Acl.AreAccessRulesProtected) "$Path does not inherit from its parent"
    $Identities = @($Acl.Access | ForEach-Object { $_.IdentityReference.Value })
    Assert-That ($Identities.Count -eq 2) "$Path has exactly two ACEs (got $($Identities -join ', '))"
    $Extra = @($Identities | Where-Object { $Allowed -notcontains $_ })
    Assert-That ($Extra.Count -eq 0) "$Path grants only SYSTEM and Administrators (extra: $($Extra -join ', '))"
}

# An earlier run (CI runs this script under 5.1, then pwsh) leaves the data root
# behind with files only SYSTEM can open, which icacls /setowner cannot touch.
# takeown uses the take-ownership privilege, so take it over and start clean.
# The grant carries no (OI)(CI): those flags only inherit, so on a file they add
# no usable ACE and a key whose DACL keeps Administrators out would stay locked.
if (Test-Path $DataRoot) {
    & takeown.exe /F $DataRoot /R /A /D Y | Out-Null
    & icacls.exe $DataRoot /grant "*S-1-5-32-544:F" /T /C | Out-Null
    Remove-Item -LiteralPath $DataRoot -Recurse -Force
}

# --- 1. A user-owned data directory is refused, not repaired --------------------------
# The runner's admin token owns what it creates as Administrators, so make the
# directory look the way a standard user's would: owned by a user, writable by
# Users, holding a file they planted.
New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
$Planted = Join-Path $DataDir "planted.db"
Set-Content -Path $Planted -Value "squatter"
& icacls.exe $DataRoot /setowner $env:USERNAME /T /C | Out-Null
& icacls.exe $DataRoot /grant "*S-1-5-32-545:(OI)(CI)(M)" /T /C | Out-Null
Assert-That ((Get-Acl $DataDir).Owner -notlike "*Administrators") "precondition: the data dir starts user-owned"

$Code = Invoke-Installer @()
Assert-That ($Code -ne 0) "install.ps1 refuses a user-owned data dir (exit $Code)"
Assert-That (Test-Path $Planted) "the refused tree was left untouched"
Assert-That ((Get-Acl $DataDir).Owner -notlike "*Administrators") "the refused tree was not re-owned"
Remove-Item -LiteralPath $DataRoot -Recurse -Force

# --- 2. An admin-owned directory with an extra user ACE is replaced wholesale -----------
New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
& icacls.exe $DataRoot /grant "*S-1-5-32-545:(OI)(CI)(M)" | Out-Null
& icacls.exe $DataDir /grant "*S-1-5-32-545:(OI)(CI)(M)" | Out-Null
Assert-That ((Get-Acl $DataDir).Access.Count -gt 2) "precondition: the data dir carries an extra user ACE"

Assert-That ((Invoke-Installer @()) -eq 0) "install.ps1 succeeds over an admin-owned data dir"
Assert-TwoAce $DataRoot
Assert-TwoAce $DataDir

# Trust is on by default: the service wrote its certificate during the install
# and install-ca put exactly that certificate in LocalMachine\Root.
$CertFile = Join-Path $DataDir "certs\server.crt"
Assert-That (Test-Path -LiteralPath $CertFile) "the install had the service write its certificate"
$Trusted = New-Object Security.Cryptography.X509Certificates.X509Certificate2 $CertFile
Assert-That (Test-Path "Cert:\LocalMachine\Root\$($Trusted.Thumbprint)") "the service's certificate is trusted in LocalMachine\Root"
$TrustedSha256 = ($Trusted.GetCertHash([Security.Cryptography.HashAlgorithmName]::SHA256) | ForEach-Object { $_.ToString("X2") }) -join ":"

# --- 3. Service shape -----------------------------------------------------------------
$Service = Get-CimInstance Win32_Service -Filter "Name='Trellis'"
Assert-That ($null -ne $Service) "service Trellis exists"
Assert-That ($Service.StartName -eq "LocalSystem") "service runs as LocalSystem (got $($Service.StartName))"
Assert-That ($Service.StartMode -eq "Auto") "service starts automatically (got $($Service.StartMode))"
Assert-That ($Service.State -eq "Running") "the install started the service (got $($Service.State))"

# The scan helper (ADR-0015): installed, started at every sign-in, and the
# service listens for it on a socket only it can create.
$Helper = Join-Path $InstallDir "trellis-scanhelper.exe"
Assert-That (Test-Path -LiteralPath $Helper) "the scan helper is installed"
$RunEntry = (Get-ItemProperty "HKLM:\Software\Microsoft\Windows\CurrentVersion\Run" -ErrorAction SilentlyContinue).TrellisScanHelper
Assert-That ($RunEntry -eq "`"$Helper`"") "the scan helper starts at sign-in (got $RunEntry)"
$RunDir = Join-Path $DataRoot "run"
$RunAcl = Get-Acl -LiteralPath $RunDir
$OnDir = @($RunAcl.Access | Where-Object {
    $_.IdentityReference.Value -eq "NT AUTHORITY\INTERACTIVE" -and $_.PropagationFlags -ne "InheritOnly"
})
Assert-That ($OnDir.Count -eq 1 -and ($OnDir[0].FileSystemRights -band [Security.AccessControl.FileSystemRights]::CreateFiles) -eq 0) "interactive users may enter the socket directory but not create in it"
$Socket = Join-Path $RunDir "scan.sock"
for ($i = 0; $i -lt 30 -and -not (Test-Path -LiteralPath $Socket); $i++) { Start-Sleep -Seconds 1 }
Assert-That (Test-Path -LiteralPath $Socket) "the service listens for the scan helper at $Socket"
$OnSocket = @((Get-Acl -LiteralPath $Socket).Access | Where-Object { $_.IdentityReference.Value -eq "NT AUTHORITY\INTERACTIVE" })
Assert-That ($OnSocket.Count -eq 1 -and ($OnSocket[0].FileSystemRights -band [Security.AccessControl.FileSystemRights]::WriteData) -ne 0) "interactive users may connect to the socket"

# The update task runs `trellisd update --scheduled` as SYSTEM; the service
# starts it by this name when an administrator presses Install.
$Task = Get-ScheduledTask -TaskName "Trellis Update" -ErrorAction SilentlyContinue
Assert-That ($null -ne $Task) "the update task is registered"
Assert-That ($Task.Principal.UserId -in @("SYSTEM", "S-1-5-18")) "the update task runs as SYSTEM"
Assert-That ($Task.Actions[0].Execute -eq (Join-Path $InstallDir "trellisd.exe") -and $Task.Actions[0].Arguments -eq "update --scheduled") "the update task runs trellisd update --scheduled"

# The verb itself, elevated as the task runs it: the mode is saved, and with no
# Install pressed the scheduled run exits before any network call.
& (Join-Path $InstallDir "trellisd.exe") update --mode check
Assert-That ($LASTEXITCODE -eq 0) "trellisd update --mode check succeeds elevated"
& (Join-Path $InstallDir "trellisd.exe") update --scheduled
Assert-That ($LASTEXITCODE -eq 0) "trellisd update --scheduled exits cleanly with nothing requested"
Start-ScheduledTask -TaskName "Trellis Update"
$Deadline = (Get-Date).AddMinutes(2)
do {
    Start-Sleep -Seconds 1
    $Run = Get-ScheduledTaskInfo -TaskName "Trellis Update"
    # 267011: not run yet; 267009: still running.
} while ($Run.LastTaskResult -in @(267009, 267011) -and (Get-Date) -lt $Deadline)
Assert-That ($Run.LastTaskResult -eq 0) "the update task runs as SYSTEM and exits 0 (got $($Run.LastTaskResult))"

# --- 4. A junction makes the installer refuse -----------------------------------------
$Target = Join-Path $env:RUNNER_TEMP "junction-target"
$Junction = Join-Path $DataDir "junction"
New-Item -ItemType Directory -Force -Path $Target | Out-Null
New-Item -ItemType Junction -Path $Junction -Target $Target | Out-Null
$Code = Invoke-Installer @()
Assert-That ($Code -ne 0) "install.ps1 refuses a data dir containing a junction (exit $Code)"
& cmd.exe /c rmdir $Junction
Assert-That (-not (Test-Path $Junction)) "the test junction was removed"

# --- 5. Run it ------------------------------------------------------------------------
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service start exited $LASTEXITCODE" }

$Version = $null
for ($i = 0; $i -lt 30 -and $null -eq $Version; $i++) {
    try {
        # The service's certificate is self-signed; verifying it is not what
        # this check is about.
        $Version = Invoke-RestMethod -Uri "$Url/__version" -TimeoutSec 2 -SkipCertificateCheck
    } catch {
        Start-Sleep -Seconds 1
    }
}
if ($null -eq $Version) { Show-ServiceLog; throw "$Url/__version never answered" }
Assert-That (-not [string]::IsNullOrEmpty($Version.version)) "/__version reports a version ($($Version.version))"
Assert-That (-not [string]::IsNullOrEmpty($Version.uiBuildHash) -and $Version.uiBuildHash -ne "unknown") "/__version reports an embedded UI hash"
Assert-That ($Version.tlsFingerprint -eq $TrustedSha256) "the service serves the certificate the install trusted ($($Version.tlsFingerprint) vs $TrustedSha256)"

# Every daemon asks for a session (ADR-0012): an RPC with none is refused.
$Rpc = & curl.exe -sk -o NUL -w "%{http_code}" -X POST -H "Content-Type: application/json" -d "{}" "$Url/trellis.daemon.v1.DaemonService/GetConfig"
Assert-That ($Rpc -eq "401") "an anonymous RPC is refused with 401 (got $Rpc)"

# The fresh service is unclaimed and wrote its setup code under its data
# directory, through securedir as LocalSystem. That the file
# exists and the setup status names it is the service-mode proof of the trust model.
$Status = Invoke-RestMethod -Uri "$Url/api/v1/setup/status" -TimeoutSec 5 -SkipCertificateCheck
Assert-That ($Status.needsSetup) "the fresh service is unclaimed"
$CodeFile = Join-Path $DataDir "setup\setup-code"
Assert-That ($Status.setupCodeStep.file -eq $CodeFile) "the setup status names the setup code file ($($Status.setupCodeStep.file))"
Assert-That (Test-Path -LiteralPath $CodeFile) "the setup code file exists"
# The operator is an administrator, and the setup page is the only way to an
# account on the service, so an administrator must be able to read the code.
$SetupCode = (Get-Content -LiteralPath $CodeFile -Raw).Trim()
Assert-That (-not [string]::IsNullOrEmpty($SetupCode)) "an administrator can read the setup code"

# Claim it through the setup page, as the operator does. The password is
# generated here; this service is torn down at the end of the job.
$Password = [Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(18))
$Body = @{ code = $SetupCode; username = "ci-operator"; password = $Password; updates = "off" } | ConvertTo-Json
$Claim = Invoke-WebRequest -Uri "$Url/api/v1/setup/complete" -Method Post -Body $Body -ContentType "application/json" -SkipCertificateCheck -SkipHttpErrorCheck
Assert-That ($Claim.StatusCode -eq 200) "setup with the code claims the service (got $($Claim.StatusCode): $($Claim.Content))"

# --- 5b. Restart: the second start verifies directories the service created --------
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service restart exited $LASTEXITCODE" }
$Session = Wait-Session "after a restart"
Assert-That ($Session.claimed) "the account survives a service restart"
$Login = Invoke-WebRequest -Uri "$Url/api/v1/auth/login" -Method Post -ContentType "application/json" -SkipCertificateCheck -SkipHttpErrorCheck `
    -Body (@{ username = "ci-operator"; password = $Password } | ConvertTo-Json)
Assert-That ($Login.StatusCode -eq 200) "the operator signs in after a restart (got $($Login.StatusCode))"

# --- 5c. Upgrade in place after the service has run ----------------------------------
# The service has now written its TLS key, credential store and setup files under
# the data directory. install.ps1 re-verifies every owner under it on an
# upgrade, so it must be able to read what the service wrote.
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
$CertDir = Join-Path $DataDir "certs"
& icacls.exe $CertDir | Out-Host
& icacls.exe (Join-Path $CertDir "server.key") | Out-Host
# An earlier release registered the service for whichever trellisd.exe ran
# `service install`. Point it at a copy elsewhere, and give it a setting the
# upgrading shell does not name: the upgrade must move the registration to the
# install directory and keep the setting.
$ServiceKey = "HKLM:\SYSTEM\CurrentControlSet\Services\Trellis"
$Elsewhere = Join-Path $env:RUNNER_TEMP "trellis-elsewhere"
New-Item -ItemType Directory -Force -Path $Elsewhere | Out-Null
Copy-Item $Daemon (Join-Path $Elsewhere "trellisd.exe") -Force
& sc.exe config Trellis binPath= "`"$(Join-Path $Elsewhere 'trellisd.exe')`" service run" | Out-Host
$ServiceEnv = @((Get-ItemProperty $ServiceKey).Environment | Where-Object { $_ }) + "TRELLIS_ADDR=127.0.0.1:8446"
Set-ItemProperty $ServiceKey -Name Environment -Value ([string[]]$ServiceEnv) -Type MultiString
Assert-That ((Invoke-Installer @()) -eq 0) "install.ps1 upgrades in place over a data dir the service has written to"
$ImagePath = (Get-ItemProperty $ServiceKey).ImagePath
Assert-That ($ImagePath -like "*$Daemon*") "the upgrade moved the service to $Daemon (got $ImagePath)"
Assert-That (@((Get-ItemProperty $ServiceKey).Environment) -contains "TRELLIS_ADDR=127.0.0.1:8446") "the upgrade kept the service's TRELLIS_ADDR"
Remove-Item -Recurse -Force $Elsewhere
Assert-That ((Get-Service Trellis).Status -eq "Running") "the upgrade started the service again"
$Session = Wait-Session "after the upgrade"
Assert-That ($Session.claimed) "the account survives the upgrade"

# --- 5d. -Uninstall removes the trust while the certificate is still there ---------
# A throwaway copy of the tree is not needed: uninstalling and reinstalling here
# leaves the data directory, and with it the certificate, in place.
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
Assert-That (Test-Path -LiteralPath (Join-Path $env:ProgramData "Mustard Seed Networks\Trellis\trust\trusted-root.crt")) "the install recorded the certificate it trusted"
Assert-That ((Invoke-Installer @("-Uninstall")) -eq 0) "install.ps1 -Uninstall succeeds"
Assert-That (-not (Test-Path "Cert:\LocalMachine\Root\$($Trusted.Thumbprint)")) "-Uninstall removed the trust it added"
Assert-That ((Invoke-Installer @("-SkipTrust")) -eq 0) "install.ps1 -SkipTrust reinstalls"
Assert-That (-not (Test-Path "Cert:\LocalMachine\Root\$($Trusted.Thumbprint)")) "-SkipTrust leaves the certificate untrusted"
Assert-That ((Get-Service Trellis).Status -eq "Running") "the reinstall started the service"

# --- 6. Stop; a missing data directory makes the service refuse to start --------------
# The service sets no TRELLIS_DATA_DIR, as the fleet MSI does not: it uses the
# default every CLI verb does. It only verifies that directory; an elevated
# `trellisd setup reset`, which the MSI runs before starting the service,
# creates it for SYSTEM and Administrators alone.
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
Assert-That ((Get-Service Trellis).Status -eq "Stopped") "service stopped"
$Registered = @((Get-ItemProperty $ServiceKey).Environment | Where-Object { $_ -like "TRELLIS_DATA_DIR=*" })
Assert-That ($Registered.Count -eq 0) "the service runs on the default data dir (got $($Registered -join ', '))"

# A plain delete, as an administrator removing the surveys would do it. Not
# Remove-Item -Force: that rewrites each file's attributes first, which needs a
# right on the file itself rather than delete-child on its directory.
& cmd.exe /c rmdir /s /q $DataDir
Assert-That (-not (Test-Path -LiteralPath $DataDir)) "an administrator can delete the data dir the service wrote to"
& $Daemon service start
Assert-That ($LASTEXITCODE -ne 0) "service start fails when the data dir is missing (exit $LASTEXITCODE)"
$Logged = (Test-Path $LogFile) -and ((Get-Content $LogFile -Raw) -match "does not exist")
Assert-That $Logged "the service logged that the data dir does not exist"
Assert-That (-not (Test-Path $DataDir)) "the service did not create the missing data dir"

& $Daemon setup reset | Out-Host
Assert-That ($LASTEXITCODE -eq 0) "setup reset recreates the default data dir (exit $LASTEXITCODE)"
Assert-TwoAce $DataDir
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service start exited $LASTEXITCODE over the recreated data dir" }
Wait-Session "after setup reset recreated the data dir" | Out-Null
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }

# --- 7. Uninstall ---------------------------------------------------------------------
Assert-That ((Invoke-Installer @("-Uninstall")) -eq 0) "install.ps1 -Uninstall succeeds"
Assert-That ($null -eq (Get-Service Trellis -ErrorAction SilentlyContinue)) "service removed"
$RunEntry = (Get-ItemProperty "HKLM:\Software\Microsoft\Windows\CurrentVersion\Run" -ErrorAction SilentlyContinue).TrellisScanHelper
Assert-That ($null -eq $RunEntry) "the scan helper no longer starts at sign-in"
Assert-That ($null -eq (Get-ScheduledTask -TaskName "Trellis Update" -ErrorAction SilentlyContinue)) "the update task removed"
Assert-That (-not (Test-Path $InstallDir)) "program files removed"
Assert-That (Test-Path $DataRoot) "the data root was kept"
