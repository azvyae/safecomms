# Installs SafeComms for the current user. No administrator rights needed.
# Source: https://github.com/azvyae/safecomms
function Install-SafeComms {
    $ErrorActionPreference = 'Stop'
    # The progress bar makes downloads very slow in Windows PowerShell 5.1.
    $ProgressPreference = 'SilentlyContinue'
    if ($PSVersionTable.PSVersion.Major -lt 6) {
        [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    }

    # The version a program reports, or nothing when it cannot be told.
    function Read-Version($program) {
        $ErrorActionPreference = 'SilentlyContinue'
        $setting = $env:SAFECOMMS_NO_UPDATE
        $env:SAFECOMMS_NO_UPDATE = '1'
        try {
            $said = [string]@(& $program version 2>$null)[0]
            if ($said -like 'safecomms *') { $said.Substring(10).Trim() }
        }
        catch { }
        finally { $env:SAFECOMMS_NO_UPDATE = $setting }
    }

    # A 32 bit or emulated PowerShell names the real processor in the second variable.
    $processor = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $file = switch ($processor) {
        'ARM64' { 'safecomms-windows-arm64.exe' }
        'AMD64' { 'safecomms-windows-amd64.exe' }
        default { throw "SafeComms has no build for this processor ($processor)." }
    }
    $from = 'https://github.com/azvyae/safecomms/releases/latest/download/'
    $folder = Join-Path $env:LOCALAPPDATA 'Programs\SafeComms'
    $target = Join-Path $folder 'safecomms.exe'
    $old = "$target.old"
    $replaced = $false
    $before = ''
    $work = Join-Path ([IO.Path]::GetTempPath()) ('safecomms-' + [Guid]::NewGuid().ToString('N'))

    New-Item -ItemType Directory -Force -Path $work | Out-Null
    try {
        Write-Host "Downloading $file"
        $exe = Join-Path $work $file
        $sums = Join-Path $work 'checksums.txt'
        Invoke-WebRequest -UseBasicParsing -Uri ($from + $file) -OutFile $exe
        Invoke-WebRequest -UseBasicParsing -Uri ($from + 'checksums.txt') -OutFile $sums

        $line = Get-Content $sums | Where-Object { ($_ -split '\s+\*?')[1] -eq $file } | Select-Object -First 1
        if (-not $line) { throw "checksums.txt does not list $file, so nothing was installed." }
        $expected = ($line -split '\s+')[0]
        $actual = (Get-FileHash -Path $exe -Algorithm SHA256).Hash
        if ($actual -ne $expected) { throw "The downloaded file does not match its SHA-256 checksum, so nothing was installed. Run the command again." }

        New-Item -ItemType Directory -Force -Path $folder | Out-Null
        if (Test-Path -LiteralPath $target) {
            $before = Read-Version $target
            # Windows does not let a running program be overwritten, but it can be renamed.
            try {
                if (Test-Path -LiteralPath $old) { Remove-Item -Force -LiteralPath $old -ErrorAction SilentlyContinue }
                Rename-Item -LiteralPath $target -NewName 'safecomms.exe.old'
            }
            catch { throw 'The old SafeComms could not be moved aside. Close every SafeComms window, then run the install line again.' }
            $replaced = $true
        }
        try { Move-Item -Force -LiteralPath $exe -Destination $target }
        catch {
            if ($replaced) { Move-Item -Force -LiteralPath $old -Destination $target -ErrorAction SilentlyContinue }
            throw "Could not write $target. Close every SafeComms window, then run the install line again."
        }
        # This fails while the old program still runs. SafeComms removes the file at its next start.
        try { if (Test-Path -LiteralPath $old) { Remove-Item -Force -LiteralPath $old -ErrorAction SilentlyContinue } }
        catch { }
    }
    finally { Remove-Item -Recurse -Force -Path $work -ErrorAction SilentlyContinue }

    $user = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (($user -split ';') -notcontains $folder) {
        [Environment]::SetEnvironmentVariable('Path', ((@($user -split ';') + $folder | Where-Object { $_ }) -join ';'), 'User')
    }
    if (($env:Path -split ';') -notcontains $folder) { $env:Path = "$env:Path;$folder" }

    Write-Host ''
    if ($replaced) {
        $after = Read-Version $target
        if (-not $before) { $before = 'the old version' }
        if (-not $after) { $after = 'the new version' }
        Write-Host "Replaced $before with $after"
    }
    Write-Host "SafeComms is installed in $target"
    Write-Host 'Start it with:  safecomms'
    Write-Host 'Windows that were already open (cmd or another terminal) must be closed and opened again first.'
    Write-Host ''
    Write-Host 'To remove it, delete this folder:'
    Write-Host "  Remove-Item -Recurse `"$folder`""
}

Install-SafeComms
