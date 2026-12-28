# End-to-end check of the Windows installer and service, run by the
# windows-service job in ci.yml on an elevated windows-latest runner, after the
# fleet's windows-msi-smoke action has proven the MSI's own contract (firewall
# rule, trust, shortcut, Run value, runtime directory, a clean uninstall).
#
#   scripts/test-windows-msi.ps1 -Msi <path of the MSI>
#
# Fails on the first broken assertion or non-zero exit.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Msi
)

$ErrorActionPreference = "Stop"

$Msi = (Resolve-Path -LiteralPath $Msi).Path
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

# Installs, repairs or removes silently and returns msiexec's exit code. The
# log is kept for the failure output.
function Invoke-Msi([string]$Verb) {
    $script:MsiLog = Join-Path $env:RUNNER_TEMP "trellis-msi-$($Verb.Trim('/')).log"
    $Run = Start-Process -FilePath msiexec.exe -Wait -PassThru -ArgumentList $Verb, "`"$Msi`"", "/qn", "/norestart", "/l*v", "`"$script:MsiLog`""
    return $Run.ExitCode
}

function Assert-Msi([string]$Verb, [string]$Message) {
    $Code = Invoke-Msi $Verb
    if ($Code -ne 0) { Get-Content -LiteralPath $script:MsiLog -Tail 60 | Out-Host; Show-ServiceLog }
    Assert-That ($Code -eq 0) "$Message (exit $Code)"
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

# The smoke test purged the data root; anything still here is from a run before.
# Its files may be SYSTEM's alone, which icacls /setowner cannot touch, so take
# it over with the take-ownership privilege. The grant carries no (OI)(CI):
# those flags only inherit, so on a file they add no usable ACE.
if (Test-Path $DataRoot) {
    & takeown.exe /F $DataRoot /R /A /D Y | Out-Null
    & icacls.exe $DataRoot /grant "*S-1-5-32-544:F" /T /C | Out-Null
    Remove-Item -LiteralPath $DataRoot -Recurse -Force
}

# --- 1. A user-owned data directory is refused, not taken over -----------------------
# Anyone may create folders under %ProgramData% before the install. The runner's
# admin token owns what it creates as Administrators, so make the directory look
# the way a standard user's would: owned by a user, writable by Users, holding a
# file they planted.
New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
$Planted = Join-Path $DataDir "planted.db"
Set-Content -Path $Planted -Value "squatter"
& icacls.exe $DataRoot /setowner $env:USERNAME /T /C | Out-Null
& icacls.exe $DataRoot /grant "*S-1-5-32-545:(OI)(CI)(M)" /T /C | Out-Null
Assert-That ((Get-Acl $DataDir).Owner -notlike "*Administrators") "precondition: the data dir starts user-owned"

$Code = Invoke-Msi "/i"
Assert-That ($Code -ne 0) "the MSI does not install over a user-owned data dir (exit $Code)"
Assert-That ($null -eq (Get-Service Trellis -ErrorAction SilentlyContinue)) "the failed install left no service"
Assert-That (Test-Path $Planted) "the refused data dir was left untouched"
Assert-That ((Get-Acl $DataDir).Owner -notlike "*Administrators") "the refused data dir was not re-owned"
& takeown.exe /F $DataRoot /R /A /D Y | Out-Null
& icacls.exe $DataRoot /grant "*S-1-5-32-544:F" /T /C | Out-Null
Remove-Item -LiteralPath $DataRoot -Recurse -Force

# --- 2. Install -----------------------------------------------------------------------
# Settings asks this before it saves a request: is the update task there and enabled?
function Assert-Updater([string]$Expected) {
    $env:TRELLIS_TEST_UPDATER = $Expected
    & (Join-Path (Split-Path $Msi) "updatepolicy.test.exe") "-test.v" "-test.run" '^TestTheUpdaterOnThisHost$' | Out-Host
    Assert-That ($LASTEXITCODE -eq 0) "Trellis finds its update task $Expected"
}
Assert-Updater "missing"
Assert-Msi "/i" "the MSI installs"
Assert-Updater "ready"
Assert-TwoAce $DataRoot
Assert-TwoAce $DataDir

# Trust is on by default: the service wrote its certificate during the install
# and install-ca put the authority that signed it in LocalMachine\Root. The file
# holds both, the server certificate first.
$CertFile = Join-Path $DataDir "certs\server.crt"
Assert-That (Test-Path -LiteralPath $CertFile) "the install had the service write its certificate"
$Chain = [Security.Cryptography.X509Certificates.X509Certificate2Collection]::new()
$Chain.ImportFromPemFile($CertFile)
Assert-That ($Chain.Count -eq 2) "the certificate file holds the server certificate and its authority (got $($Chain.Count))"
$Served, $Authority = $Chain
Assert-That (Test-Path "Cert:\LocalMachine\Root\$($Authority.Thumbprint)") "the authority is trusted in LocalMachine\Root"
Assert-That (-not (Test-Path "Cert:\LocalMachine\Root\$($Served.Thumbprint)")) "the server certificate itself is not in LocalMachine\Root"
# What /__version reports is the certificate a person trusts: the authority.
$TrustedSha256 = ($Authority.GetCertHash([Security.Cryptography.HashAlgorithmName]::SHA256) | ForEach-Object { $_.ToString("X2") }) -join ":"

# --- 3. Service shape -----------------------------------------------------------------
$Service = Get-CimInstance Win32_Service -Filter "Name='Trellis'"
Assert-That ($null -ne $Service) "service Trellis exists"
Assert-That ($Service.StartName -eq "LocalSystem") "service runs as LocalSystem (got $($Service.StartName))"
Assert-That ($Service.StartMode -eq "Auto") "service starts automatically (got $($Service.StartMode))"
Assert-That ($Service.State -eq "Running") "the install started the service (got $($Service.State))"

# The service listens for the scan helper on a socket only it can create
# (ADR-0015).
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
# schtasks keeps the quotes the path is registered with.
$TaskRuns = "$($Task.Actions[0].Execute.Trim('"')) $($Task.Actions[0].Arguments)"
# The task first looks for a program that an unfinished update moved aside.
Assert-That ($TaskRuns.EndsWith("else `"$Daemon`" update --scheduled")) "the update task runs trellisd update --scheduled (got $TaskRuns)"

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

# --- 4. Run it ------------------------------------------------------------------------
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
Assert-That ($Version.tlsFingerprint -eq $TrustedSha256) "/__version reports the authority in the certificate file ($($Version.tlsFingerprint) vs $TrustedSha256)"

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

# --- 4b. Restart: the second start verifies directories the service created --------
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service restart exited $LASTEXITCODE" }
$Session = Wait-Session "after a restart"
Assert-That ($Session.claimed) "the account survives a service restart"
$Login = Invoke-WebRequest -Uri "$Url/api/v1/auth/login" -Method Post -ContentType "application/json" -SkipCertificateCheck -SkipHttpErrorCheck `
    -Body (@{ username = "ci-operator"; password = $Password } | ConvertTo-Json)
Assert-That ($Login.StatusCode -eq 200) "the operator signs in after a restart (got $($Login.StatusCode))"

# --- 4b2. Backup and restore from an administrator's console -------------------------
# The TLS key is the service's alone: an administrator may not read it. A backup
# has to hold it all the same, and a restore has to leave it that way, or the
# service generates a certificate no browser trusts yet.
function Get-KeyAccess {
    [IO.FileSystemAclExtensions]::GetAccessControl([IO.FileInfo]::new($KeyFile), "Access").GetSecurityDescriptorSddlForm("Access")
}
$KeyFile = Join-Path $DataDir "certs\server.key"
$KeyAccess = Get-KeyAccess
$Archive = Join-Path $env:RUNNER_TEMP "trellis-backup.tar.gz"
Assert-That (-not [Security.Principal.WindowsIdentity]::GetCurrent().IsSystem) "precondition: this console is an administrator's, not the service's"
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
& $Daemon backup -o $Archive | Out-Host
Assert-That ($LASTEXITCODE -eq 0) "an administrator can back up the installed service (exit $LASTEXITCODE)"
& $Daemon restore $Archive | Out-Host
Assert-That ($LASTEXITCODE -eq 0) "an administrator can restore the backup (exit $LASTEXITCODE)"
$Restored = Get-KeyAccess
Remove-Item -LiteralPath $Archive
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service start exited $LASTEXITCODE after a restore" }
Assert-That (Wait-Session "after a restore").claimed "the account survives the restore"
$Version = Invoke-RestMethod -Uri "$Url/__version" -TimeoutSec 5 -SkipCertificateCheck
Assert-That ($Version.tlsFingerprint -eq $TrustedSha256) "the service still serves the same certificate ($($Version.tlsFingerprint) vs $TrustedSha256)"
Assert-That ($Restored -eq $KeyAccess) "the restored key is the service's alone ($Restored, was $KeyAccess)"
$Login = Invoke-WebRequest -Uri "$Url/api/v1/auth/login" -Method Post -ContentType "application/json" -SkipCertificateCheck -SkipHttpErrorCheck `
    -Body (@{ username = "ci-operator"; password = $Password } | ConvertTo-Json)
Assert-That ($Login.StatusCode -eq 200) "the operator signs in after a restore (got $($Login.StatusCode))"

# --- 4b3. trellisd run by hand beside the service --------------------------------------
# It would leave files in the service's directory that the service then refuses, so it
# stops before it opens or writes anything there, whether the service runs or not.
# The listing of a folder can show an old time for a folder in it, so each is asked itself.
function Get-DataTree {
    (Get-ChildItem -LiteralPath $DataRoot -Recurse -Force | Sort-Object FullName | ForEach-Object {
        $Item = if ($_.PSIsContainer) { [IO.DirectoryInfo]::new($_.FullName) } else { [IO.FileInfo]::new($_.FullName) }
        $Access = [IO.FileSystemAclExtensions]::GetAccessControl($Item, "Access, Owner").GetSecurityDescriptorSddlForm("Access, Owner")
        "$($_.FullName) $($_.Length) $([IO.File]::GetLastWriteTimeUtc($_.FullName).Ticks) $Access"
    }) -join "`n"
}
# Runs trellisd by hand and returns what it says once it has ended, or fails when
# it is still running after 30 seconds.
function Invoke-ByHand([string]$Dir) {
    $Said = Join-Path $env:RUNNER_TEMP "by-hand.txt"
    $Run = Start-Process -FilePath $Daemon -PassThru -NoNewWindow -RedirectStandardError $Said -Environment @{ TRELLIS_DATA_DIR = $Dir }
    $null = $Run.Handle # or the exit code is lost
    if (-not $Run.WaitForExit(30000)) { $Run.Kill(); throw "trellisd serves $Dir by hand beside the service" }
    Assert-That ($Run.ExitCode -ne 0) "trellisd does not start by hand on '$Dir' (exit $($Run.ExitCode))"
    return Get-Content -LiteralPath $Said -Raw
}
$Junction = Join-Path $env:RUNNER_TEMP "trellis-junction"
New-Item -ItemType Junction -Path $Junction -Target $DataDir | Out-Null
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
$Before = Get-DataTree
foreach ($Dir in "", $DataDir, $Junction) {
    $Said = Invoke-ByHand $Dir
    Assert-That ($Said -like "*belongs to the installed service Trellis*Start-Service Trellis*") "it names the service and how to start it ($Said)"
}
$After = Get-DataTree
if ($After -cne $Before) { Compare-Object ($Before -split "`n") ($After -split "`n") -CaseSensitive | Format-Table -Wrap | Out-Host }
Assert-That ($After -ceq $Before) "the service's directory is as it was"
[IO.Directory]::Delete($Junction)

# Files that are open to another account. setup reset puts that right and keeps
# the certificate that people trust.
$Me = [Security.Principal.WindowsIdentity]::GetCurrent().User
$CertDir = Split-Path $CertFile
foreach ($Path in $CertDir, $CertFile) {
    & icacls.exe $Path /grant "*$($Me):F" | Out-Null
    Assert-That ($LASTEXITCODE -eq 0) "precondition: $Path is open to this account"
}
& $Daemon service start
Assert-That ($LASTEXITCODE -ne 0) "the service refuses a certificate that somebody else can change (exit $LASTEXITCODE)"
& $Daemon setup reset | Out-Host
Assert-That ($LASTEXITCODE -eq 0) "setup reset repairs it (exit $LASTEXITCODE)"
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service start exited $LASTEXITCODE after the repair" }
Assert-That (Wait-Session "after the repaired access").claimed "the account survives it"
$Version = Invoke-RestMethod -Uri "$Url/__version" -TimeoutSec 5 -SkipCertificateCheck
Assert-That ($Version.tlsFingerprint -eq $TrustedSha256) "the service still serves the same certificate"
$Said = Invoke-ByHand $DataDir
Assert-That ($Said -like "*belongs to the installed service Trellis*") "it does not start by hand beside the running service either"

# --- 4c. Repair after an in-place update -----------------------------------------------
# Up to 0.29.0 `trellisd update` replaced trellisd.exe behind Windows Installer's
# back, and the updater still moves it aside before it installs the MSI: it
# renames the running one to trellisd.exe.old and puts the new one in its
# place. The MSI must still manage the install afterwards, with the service's
# own settings kept.
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
Move-Item -LiteralPath $Daemon -Destination "$Daemon.old"
Copy-Item -LiteralPath "$Daemon.old" -Destination $Daemon
# Bytes after the image, so the file differs and still runs.
Add-Content -LiteralPath $Daemon -Value "a later version" -NoNewline
$ServiceKey = "HKLM:\SYSTEM\CurrentControlSet\Services\Trellis"
Set-ItemProperty $ServiceKey -Name Environment -Value ([string[]]@("TRELLIS_ADDR=127.0.0.1:8446")) -Type MultiString
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "the updated trellisd did not start ($LASTEXITCODE)" }
Wait-Session "after the in-place update" | Out-Null

Assert-Msi "/fa" "the MSI repairs an install that updated itself"
Assert-That ((Get-FileHash $Daemon).Hash -eq (Get-FileHash "$Daemon.old").Hash) "the repair put the MSI's trellisd.exe back"
Remove-Item -LiteralPath "$Daemon.old"
Assert-That (@((Get-ItemProperty $ServiceKey).Environment) -contains "TRELLIS_ADDR=127.0.0.1:8446") "the repair kept the service's TRELLIS_ADDR"
Assert-That ((Get-Service Trellis).Status -eq "Running") "the repair started the service again"
$Session = Wait-Session "after the repair"
Assert-That ($Session.claimed) "the account survives the repair"

# --- 5. Stop; a missing data directory makes the service refuse to start --------------
# The MSI sets no TRELLIS_DATA_DIR: the service uses the default every CLI verb
# does. It only verifies that directory; an elevated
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

# --- 5b. The log directory: a missing one is made, a link in its place is refused -----
$LogDir = Split-Path -Parent $LogFile
& cmd.exe /c rmdir /s /q $LogDir
Assert-That (-not (Test-Path -LiteralPath $LogDir)) "precondition: the log dir is missing"
& $Daemon service start
Assert-That ($LASTEXITCODE -eq 0) "the service starts without a log dir (exit $LASTEXITCODE)"
Wait-Session "without a log dir" | Out-Null
Assert-That (Test-Path -LiteralPath $LogFile) "the service made its log dir and logs there"
Assert-TwoAce $LogDir
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }

$Elsewhere = Join-Path $env:RUNNER_TEMP "elsewhere"
New-Item -ItemType Directory -Path $Elsewhere | Out-Null
& cmd.exe /c rmdir /s /q $LogDir
& cmd.exe /c mklink /J $LogDir $Elsewhere | Out-Host
$Since = Get-Date
& $Daemon service start
Assert-That ($LASTEXITCODE -ne 0) "service start fails when the log dir is a link (exit $LASTEXITCODE)"
# The MSI registers the event source, so the event reads as its own message.
$Refusals = @(Get-WinEvent -LogName Application -MaxEvents 300 |
    Where-Object { $_.ProviderName -eq "Trellis" -and $_.TimeCreated -ge $Since } |
    ForEach-Object { "$($_.Message)" })
$Refusals | Select-Object -First 1 | Out-Host
Assert-That (@($Refusals | Where-Object { $_.Contains("refused to start") -and $_.Contains($LogDir) }).Count -gt 0) "the event log says why, and names $LogDir (events from Trellis since the start: $($Refusals.Count))"
Assert-That (@(Get-ChildItem -LiteralPath $Elsewhere -Force).Count -eq 0) "nothing was written behind the link"
& cmd.exe /c rmdir $LogDir
& $Daemon service start
Assert-That ($LASTEXITCODE -eq 0) "the service starts once the link is gone (exit $LASTEXITCODE)"
Wait-Session "once the link is gone" | Out-Null
$Served = (Invoke-RestMethod -Uri "$Url/__version" -TimeoutSec 5 -SkipCertificateCheck).tlsFingerprint
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }

# --- 5c. A link in the place of the whole folder: the repair the event names works -------
# As somebody does it who moves the data to another disk.
Assert-That ((Get-Service Trellis).Status -eq "Stopped") "precondition: the service is stopped"
Assert-That (-not [string]::IsNullOrEmpty($Served)) "precondition: the service named its certificate"
$Certificate = (Get-FileHash -LiteralPath $CertFile).Hash
$Moved = Join-Path $env:RUNNER_TEMP "moved"
& robocopy.exe $DataRoot $Moved /E /B /COPYALL /R:0 /NFL /NDL /NP | Out-Host
Assert-That ($LASTEXITCODE -lt 8) "the data is copied away (robocopy $LASTEXITCODE)"
& cmd.exe /c rmdir /s /q $DataRoot
& cmd.exe /c mklink /J $DataRoot $Moved | Out-Host
$Since = Get-Date
& $Daemon service start
Assert-That ($LASTEXITCODE -ne 0) "service start fails when the folder is a link (exit $LASTEXITCODE)"
$Refusals = @(Get-WinEvent -LogName Application -MaxEvents 300 |
    Where-Object { $_.ProviderName -eq "Trellis" -and $_.TimeCreated -ge $Since } |
    ForEach-Object { "$($_.Message)" })
$Refusals | Select-Object -First 1 | Out-Host
Assert-That (@($Refusals | Where-Object { $_.Contains("$DataRoot is a link") -and $_.Contains("cmd /c rmdir ""$DataRoot""") }).Count -gt 0) "the event log names the link and how to remove it"
Assert-That (@($Refusals | Where-Object { $_.Contains("inspect") }).Count -eq 0) "it does not blame the log dir"
$CopyBack = [regex]::Match(($Refusals -join "`n"), '`(robocopy [^`]+)`').Groups[1].Value
Assert-That ($CopyBack.Contains("<where you put it>")) "the event log names the command that copies the data back"

& cmd.exe /c rmdir "$DataRoot"
Assert-That (Test-Path -LiteralPath (Join-Path $Moved "data\certs\server.crt")) "removing the link leaves the data alone"
# The installer ends every trellisd before it replaces the program. But Windows keeps
# starting the service that refused to start, and one that comes in between makes the
# installer ask for a restart (3010), done all the same. Here something starts it at once.
$Keep = [hashtable]::Synchronized(@{ Stop = $false; Starts = 0 })
$Keeper = Start-ThreadJob -ScriptBlock {
    $Keep = $using:Keep
    $Waiting = [System.Diagnostics.ProcessStartInfo]::new($using:Daemon, "setup --password-stdin")
    $Waiting.RedirectStandardInput = $true
    while (-not $Keep.Stop) {
        try { $Run = [System.Diagnostics.Process]::Start($Waiting) } catch { Start-Sleep -Milliseconds 20; continue }
        $Keep.Starts++
        while (-not $Run.WaitForExit(20)) { if ($Keep.Stop) { $Run.Kill(); $Run.WaitForExit() } }
    }
}
while ($Keep.Starts -eq 0) { Start-Sleep -Milliseconds 100 }
$Before = & fsutil.exe file queryFileID $Daemon
$Code = Invoke-Msi "/fa"
Assert-That ($Code -in 0, 3010) "the installer makes the folder anew (exit $Code, trellisd started $($Keep.Starts) times)"
Assert-That ($Keep.Starts -gt 1) "a trellisd came back during the repair"
# The restart can wait only if it has nothing left to do in the program's folder. The
# list holds pairs: a file, and its new name, or nothing for one to delete.
Assert-That ((& fsutil.exe file queryFileID $Daemon) -ne $Before) "trellisd.exe on the disk is the new one already"
$Pending = @((Get-ItemProperty -LiteralPath "HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager").PSObject.Properties |
    Where-Object { $_.Name -like "PendingFileRenameOperations*" } | ForEach-Object { $_.Value })
$Pending | ForEach-Object { Write-Host "pending: $_" }
Assert-That (@($Pending | Where-Object { $_ -like "*$InstallDir*" }).Count -eq 0) "nothing waits for a restart in $InstallDir"
$Keep.Stop = $true
# In steps: with -AutoRemoveJob, Receive-Job once could not remove a job that had just ended.
$Keeper | Wait-Job | Receive-Job
$KeeperState = $Keeper.State
Remove-Job $Keeper
Assert-That ($KeeperState -eq "Completed") "what kept starting trellisd ended well ($KeeperState)"
Assert-TwoAce $DataRoot
Assert-TwoAce $DataDir
Assert-That (Test-Path -LiteralPath $RunDir) "with the scan helper's folder"
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }
$CopyFile = Join-Path $env:RUNNER_TEMP "copy-back.cmd"
Set-Content -LiteralPath $CopyFile -Value $CopyBack.Replace("<where you put it>", $Moved)
& $CopyFile | Out-Host
Assert-That ($LASTEXITCODE -lt 8) "that command copies all of it, the certificate's key too (robocopy $LASTEXITCODE)"
& $Daemon service start
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service start exited $LASTEXITCODE with the data copied back" }
Wait-Session "with the data copied back" | Out-Null
Assert-That ((Get-FileHash -LiteralPath $CertFile).Hash -eq $Certificate) "the data of before is in use"
$Version = Invoke-RestMethod -Uri "$Url/__version" -TimeoutSec 5 -SkipCertificateCheck
Assert-That ($Version.tlsFingerprint -eq $Served) "the service still serves the same certificate ($($Version.tlsFingerprint) vs $Served)"
$Copied = Get-KeyAccess
Assert-That ($Copied -eq $KeyAccess) "the copied key is the service's alone ($Copied, was $KeyAccess)"
Assert-TwoAce $DataDir
& $Daemon service stop
if ($LASTEXITCODE -ne 0) { Show-ServiceLog; throw "trellisd service stop exited $LASTEXITCODE" }

# --- 6. Uninstall ---------------------------------------------------------------------
Assert-Msi "/x" "the MSI uninstalls"
Assert-That ($null -eq (Get-Service Trellis -ErrorAction SilentlyContinue)) "service removed"
Assert-That ($null -eq (Get-ScheduledTask -TaskName "Trellis Update" -ErrorAction SilentlyContinue)) "the update task removed"
Assert-That (-not (Test-Path $InstallDir)) "program files removed"
Assert-That (Test-Path $DataRoot) "the data root was kept"
