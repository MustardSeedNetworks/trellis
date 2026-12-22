# Trellis - Windows installer.
# Run as Administrator from an extracted Trellis Windows archive.
#
#   .\install.ps1              install, or upgrade in place
#   .\install.ps1 -SkipTrust   the same, without trusting Trellis's certificate
#   .\install.ps1 -Uninstall   remove the service and the program files
#
# Installs trellisd.exe and registers the Trellis Windows service, which starts
# automatically and is started now, and installs the scan helper, which starts
# at every sign-in (ADR-0015). It registers the "Trellis Update" scheduled
# task, which runs `trellisd update --scheduled` as SYSTEM daily and when an
# administrator presses Install in Settings > Updates.
#
# The service runs as LocalSystem, so the adapter approvals it writes are
# SYSTEM's and are trusted. It serves HTTPS on loopback and asks for a
# sign-in. On first start it writes a one-time setup code to
# <data>\setup\setup-code and logs the path; open https://127.0.0.1:8446 and
# enter it to create the operator account.
#
# Windows gates WLAN scanning on the signed-in user's Location consent, which a
# service never holds (#152). trellis-scanhelper.exe runs in the user's session
# from the machine-wide Run key and scans for the service over a local socket
# under %ProgramData%\Trellis\run. It is started now for the user who ran
# this, and at sign-in for everyone.
#
# Trusting Trellis's certificate is on by default, and -SkipTrust turns it off:
# it lets your browser open Trellis without a security warning. The service
# writes its own certificate on first start; it is then trusted in
# LocalMachine\Root with `trellisd install-ca --service`, which keeps an
# administrators-only record of it. -Uninstall removes that trust by the
# record.
# Surveys are never deleted; they live under %ProgramData%\Trellis\data.
[CmdletBinding()]
param(
    [switch]$Uninstall,
    [switch]$SkipTrust
)

$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$InstallDir = Join-Path $env:ProgramFiles "Trellis"
$BinaryName = "trellisd.exe"
$HelperName = "trellis-scanhelper.exe"
$ServiceName = "Trellis"
$UpdateTask = "Trellis Update"
$SourceBinary = Join-Path $ScriptDir $BinaryName
$SourceHelper = Join-Path $ScriptDir $HelperName
$InstalledBinary = Join-Path $InstallDir $BinaryName
$InstalledHelper = Join-Path $InstallDir $HelperName
$RunKey = "HKLM:\Software\Microsoft\Windows\CurrentVersion\Run"
$RunValue = "TrellisScanHelper"
$DataRoot = Join-Path $env:ProgramData "Trellis"
$DataDir = if ($env:TRELLIS_DATA_DIR) { $env:TRELLIS_DATA_DIR } else { Join-Path $DataRoot "data" }
$CertFile = Join-Path $DataDir "certs\server.crt"

$Principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $Principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Error "Trellis installation requires an elevated PowerShell session. Reopen PowerShell as Administrator and run install.ps1 again."
    exit 1
}

function Invoke-ServiceStop {
    $Service = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if ($null -ne $Service -and $Service.Status -ne "Stopped") {
        Write-Host "  Stopping Windows service..."
        Stop-Service -Name $ServiceName -Force
        $Service.WaitForStatus("Stopped", [TimeSpan]::FromSeconds(30))
        return $true
    }
    return $false
}

function Invoke-ScanHelperStop {
    # Every user's helper, so the binary can be replaced or removed.
    Get-Process -Name "trellis-scanhelper" -ErrorAction SilentlyContinue | Stop-Process -Force
}

function Invoke-PathCleanup {
    $MachinePath = [Environment]::GetEnvironmentVariable("Path", "Machine")
    $Entries = @($MachinePath -split ";" | Where-Object { $_ -and ($_.TrimEnd("\") -ne $InstallDir) })
    [Environment]::SetEnvironmentVariable("Path", ($Entries -join ";"), "Machine")
}

if ($Uninstall) {
    Write-Host "Uninstalling Trellis..." -ForegroundColor Green
    if (Test-Path -LiteralPath $InstalledBinary) {
        # By root's record of what this install trusted, under
        # %ProgramData%\Trellis\trust: the service's certificate directory is
        # the service account's, and must not decide what is removed.
        & $InstalledBinary install-ca --uninstall --service
        if ($LASTEXITCODE -ne 0) {
            Write-Warning "Trellis's certificate was not removed from LocalMachine\Root; remove the trellisd certificate in certlm.msc."
        }
    }
    Remove-ItemProperty -Path $RunKey -Name $RunValue -ErrorAction SilentlyContinue
    Unregister-ScheduledTask -TaskName $UpdateTask -Confirm:$false -ErrorAction SilentlyContinue
    Invoke-ScanHelperStop
    if ($null -ne (Get-Service -Name $ServiceName -ErrorAction SilentlyContinue)) {
        [void](Invoke-ServiceStop)
        & $InstalledBinary service uninstall
        if ($LASTEXITCODE -ne 0) {
            $ExitCode = $LASTEXITCODE
            Write-Error "Trellis service removal failed with exit code $ExitCode."
            exit $ExitCode
        }
    }
    Invoke-PathCleanup
    if (Test-Path $InstallDir) {
        Remove-Item -Recurse -Force $InstallDir
    }
    Write-Host ""
    Write-Host "Trellis removed. Surveys in $DataDir were left in place; delete the folder to remove them." -ForegroundColor Green
    exit 0
}

foreach ($Source in @($SourceBinary, $SourceHelper)) {
    if (-not (Test-Path $Source)) {
        Write-Error "Cannot find $(Split-Path -Leaf $Source) next to install.ps1. Extract the complete archive before installing."
        exit 1
    }
}

Write-Host "Installing Trellis..." -ForegroundColor Green

[void](Invoke-ServiceStop)
Invoke-ScanHelperStop

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item $SourceBinary $InstalledBinary -Force
Copy-Item $SourceHelper $InstalledHelper -Force

$MachinePath = [Environment]::GetEnvironmentVariable("Path", "Machine")
if (@($MachinePath -split ";") -notcontains $InstallDir) {
    [Environment]::SetEnvironmentVariable("Path", "$MachinePath;$InstallDir", "Machine")
    Write-Host "  Added $InstallDir to system PATH"
}

# Run on every install, not only the first: it registers the service, or
# repoints an existing registration at $InstalledBinary with its settings
# reapplied. A service an earlier release registered for a trellisd.exe
# outside $InstallDir moves here this way. Settings the service already has
# (data directory, TRELLIS_ADDR, TLS files) are kept unless this shell sets
# them.
Write-Host "  Registering Windows service..."
& $InstalledBinary service install
if ($LASTEXITCODE -ne 0) {
    $ExitCode = $LASTEXITCODE
    Write-Error "Trellis service installation failed with exit code $ExitCode."
    exit $ExitCode
}

# The directories are secured after the service is registered and before it
# is started. Only SYSTEM and Administrators may own or write them: the
# service is LocalSystem, and roots' ifpolicy trusts only files they own.
#
# Anyone may create a folder under %ProgramData% before this script does, so an
# existing directory is trusted only if it already looks like ours, and is never
# repaired in place:
#   - missing: created with its complete security descriptor in one call, so it
#     never exists with an inherited ACL;
#   - present, owned by SYSTEM or Administrators, with nothing under it owned by
#     anyone else and no reparse point anywhere: its DACL is replaced wholesale,
#     not added to, and read back;
#   - anything else: refused, with the path, for an administrator to inspect and
#     remove. No recursive icacls over a tree someone else may have built.
$SystemSid = New-Object Security.Principal.SecurityIdentifier("S-1-5-18")
$AdminsSid = New-Object Security.Principal.SecurityIdentifier("S-1-5-32-544")
$InteractiveSid = New-Object Security.Principal.SecurityIdentifier("S-1-5-4")
$Expected = @{}
$Expected[$SystemSid.Value] = [Security.AccessControl.FileSystemRights]::FullControl
$Expected[$AdminsSid.Value] = [Security.AccessControl.FileSystemRights]::FullControl

function Get-TrustedDescriptor {
    $Security = New-Object Security.AccessControl.DirectorySecurity
    $Security.SetAccessRuleProtection($true, $false)
    $Security.SetOwner($AdminsSid)
    foreach ($Sid in @($SystemSid, $AdminsSid)) {
        $Rule = New-Object Security.AccessControl.FileSystemAccessRule($Sid, $Expected[$Sid.Value],
            "ContainerInherit, ObjectInherit", "None", "Allow")
        $Security.AddAccessRule($Rule)
    }
    return $Security
}

# Creates the directory with its descriptor in one call, so it never exists
# with the parent's inherited ACL (ProgramData lets Users create folders
# beneath it). .NET Framework (Windows PowerShell 5.1) has the
# CreateDirectory overload; .NET (PowerShell 7) moved it to
# FileSystemAclExtensions. Both create missing parents.
function Initialize-ProtectedDirectory([string]$Path, [Security.AccessControl.DirectorySecurity]$Security) {
    if ($PSVersionTable.PSEdition -eq "Core") {
        [IO.FileSystemAclExtensions]::Create([IO.DirectoryInfo]::new($Path), $Security)
    } else {
        [void][IO.Directory]::CreateDirectory($Path, $Security)
    }
}

function Assert-TrustedDescriptor([string]$Path) {
    # Windows adds Synchronize to a Modify grant when it stores it.
    $Synchronize = [Security.AccessControl.FileSystemRights]::Synchronize
    $Acl = Get-Acl -LiteralPath $Path
    $Rules = @($Acl.Access)
    $Granted = @($Rules | Where-Object {
        $Sid = $_.IdentityReference.Translate([Security.Principal.SecurityIdentifier]).Value
        $Expected.ContainsKey($Sid) -and $_.AccessControlType -eq "Allow" -and ($_.FileSystemRights -bor $Synchronize) -eq ($Expected[$Sid] -bor $Synchronize) -and -not $_.IsInherited
    })
    $Owner = $Acl.GetOwner([Security.Principal.SecurityIdentifier])
    if (-not $Acl.AreAccessRulesProtected -or $Rules.Count -ne 2 -or $Granted.Count -ne 2 -or $Owner -ne $AdminsSid) {
        $Found = ($Rules | ForEach-Object { "$($_.IdentityReference) $($_.AccessControlType) $($_.FileSystemRights) inherited=$($_.IsInherited)" }) -join "; "
        Write-Error "$Path did not end with exactly SYSTEM and Administrators (owner $Owner, protected $($Acl.AreAccessRulesProtected); found: $Found). Inspect it and remove it, then run install.ps1 again."
        exit 1
    }
}

function Protect-Directory([string]$Path) {
    if (Test-Path -LiteralPath $Path) {
        $Item = Get-Item -LiteralPath $Path -Force
        $Nested = @(Get-ChildItem -LiteralPath $Path -Recurse -Force -Attributes ReparsePoint)
        if (-not $Item.PSIsContainer -or ($Item.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $Nested.Count -gt 0) {
            Write-Error "$Path is not a plain directory or contains a junction or symbolic link. Inspect it and remove it, then run install.ps1 again."
            exit 1
        }
        $Trusted = @($SystemSid.Value, $AdminsSid.Value)
        $Owners = @(@($Item) + @(Get-ChildItem -LiteralPath $Path -Recurse -Force) | ForEach-Object {
            (Get-Acl -LiteralPath $_.FullName).GetOwner([Security.Principal.SecurityIdentifier]).Value
        })
        $Untrusted = @($Owners | Where-Object { $Trusted -notcontains $_ })
        if ($Untrusted.Count -gt 0) {
            Write-Error "$Path, or something under it, is owned by $($Untrusted[0]), not SYSTEM or Administrators. Inspect it and remove it, then run install.ps1 again."
            exit 1
        }
        Set-Acl -LiteralPath $Path -AclObject (Get-TrustedDescriptor)
    } else {
        Initialize-ProtectedDirectory $Path (Get-TrustedDescriptor)
    }
    Assert-TrustedDescriptor $Path
}

# A socket is a reparse point, which Protect-Directory refuses; the service is
# stopped, so the one it left is stale, and it makes a new one when it starts.
$RunDir = Join-Path $DataRoot "run"
Remove-Item -LiteralPath (Join-Path $RunDir "scan.sock") -Force -ErrorAction SilentlyContinue

Protect-Directory $DataRoot
if ($DataDir -ne $DataRoot) {
    Protect-Directory $DataDir
}
New-Item -ItemType Directory -Force -Path (Join-Path $DataRoot "logs") | Out-Null

# The scan helper's socket directory: interactive users may traverse it and
# read the socket's name, but only SYSTEM and Administrators create anything
# in it, so nobody else can put a socket where helpers look. The socket the
# service creates inherits read and write for interactive users, which is what
# connecting to it takes on Windows.
$RunSecurity = New-Object Security.AccessControl.DirectorySecurity
$RunSecurity.SetAccessRuleProtection($true, $false)
$RunSecurity.SetOwner($AdminsSid)
foreach ($Grant in @(
        @($SystemSid, "FullControl", "ObjectInherit", "None"),
        @($AdminsSid, "FullControl", "ObjectInherit", "None"),
        @($InteractiveSid, "ReadAndExecute", "None", "None"),
        @($InteractiveSid, "Read, Write", "ObjectInherit", "InheritOnly"))) {
    $RunSecurity.AddAccessRule((New-Object Security.AccessControl.FileSystemAccessRule($Grant[0], $Grant[1], $Grant[2], $Grant[3], "Allow")))
}
if (Test-Path -LiteralPath $RunDir) {
    Set-Acl -LiteralPath $RunDir -AclObject $RunSecurity
} else {
    Initialize-ProtectedDirectory $RunDir $RunSecurity
}

Write-Host "  Starting Windows service..."
& $InstalledBinary service start
if ($LASTEXITCODE -ne 0) {
    $ExitCode = $LASTEXITCODE
    Write-Error "Trellis service startup failed with exit code $ExitCode."
    exit $ExitCode
}

# The update task exits before any network call unless an administrator
# pressed Install or Roll back, or turned automatic installs on, so it is
# always registered. The service starts it on demand (schtasks /Run) and it
# runs daily at a randomised time otherwise.
Write-Host "  Registering the update task..."
$UpdateAction = New-ScheduledTaskAction -Execute $InstalledBinary -Argument "update --scheduled"
$UpdateTrigger = New-ScheduledTaskTrigger -Daily -At "03:00" -RandomDelay (New-TimeSpan -Hours 1)
$UpdatePrincipal = New-ScheduledTaskPrincipal -UserId "S-1-5-18" -LogonType ServiceAccount -RunLevel Highest
$UpdateSettings = New-ScheduledTaskSettingsSet -StartWhenAvailable -MultipleInstances IgnoreNew -ExecutionTimeLimit (New-TimeSpan -Hours 1)
Register-ScheduledTask -TaskName $UpdateTask -Action $UpdateAction -Trigger $UpdateTrigger -Principal $UpdatePrincipal -Settings $UpdateSettings -Force | Out-Null

# Started at every sign-in, for every user; started now, unelevated, for the
# user at this desktop (explorer.exe launches it in their own session).
Set-ItemProperty -Path $RunKey -Name $RunValue -Value "`"$InstalledHelper`""
try {
    Start-Process -FilePath "explorer.exe" -ArgumentList "`"$InstalledHelper`""
} catch {
    Write-Warning "The scan helper was not started now; it starts at the next sign-in."
}

if (-not $SkipTrust) {
    Write-Host "  Trusting Trellis's certificate: lets your browser open Trellis without a security warning (-SkipTrust to opt out)..."
    for ($i = 0; $i -lt 30 -and -not (Test-Path -LiteralPath $CertFile); $i++) {
        Start-Sleep -Seconds 1
    }
    if (Test-Path -LiteralPath $CertFile) {
        # Read once, checked to be Trellis's own constrained certificate,
        # trusted, and recorded; an earlier recorded trust is removed first.
        & $InstalledBinary install-ca --service --cert $CertFile
        if ($LASTEXITCODE -ne 0) {
            Write-Warning "The certificate was not trusted. In the web UI, use Settings > Daemon > Trust this certificate."
        }
    } else {
        Write-Warning "The service did not write its certificate. After it has started once, use Settings > Daemon > Trust this certificate in the web UI."
    }
}

Write-Host ""
Write-Host "Installation complete!" -ForegroundColor Green
Write-Host "  Service: $ServiceName (automatic start, running)"
Write-Host "  Scanner: $InstalledHelper (starts at sign-in)"
Write-Host "  Updates: scheduled task `"$UpdateTask`" (Settings > Updates chooses what it does)"
Write-Host "  Data:    $DataDir"
Write-Host ""
Write-Host "Commands (elevated):"
Write-Host "  trellisd service start      - Start the service, then open https://127.0.0.1:8446"
Write-Host "                                and enter the setup code from $DataDir\setup\setup-code"
Write-Host "  trellisd service stop       - Stop the service"
Write-Host "  trellisd service status     - Check service status"
Write-Host ""
Write-Host "Wi-Fi scanning needs Location on: Settings > Privacy & security > Location,"
Write-Host "with 'Let desktop apps access your location' allowed."
