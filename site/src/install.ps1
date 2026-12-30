# Installs SafeComms for the current user. No administrator rights needed.
# Source: https://github.com/azvyae/safecomms
function Install-SafeComms {
    $ErrorActionPreference = 'Stop'
    # The progress bar makes downloads very slow in Windows PowerShell 5.1.
    $ProgressPreference = 'SilentlyContinue'
    if ($PSVersionTable.PSVersion.Major -lt 6) {
        [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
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
        try { Move-Item -Force -Path $exe -Destination $target }
        catch { throw "Could not write $target. Close SafeComms if it is running, then run the command again." }
    }
    finally { Remove-Item -Recurse -Force -Path $work -ErrorAction SilentlyContinue }

    $user = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (($user -split ';') -notcontains $folder) {
        [Environment]::SetEnvironmentVariable('Path', ((@($user -split ';') + $folder | Where-Object { $_ }) -join ';'), 'User')
    }
    if (($env:Path -split ';') -notcontains $folder) { $env:Path = "$env:Path;$folder" }

    Write-Host ''
    Write-Host "SafeComms is installed in $target"
    Write-Host 'Start it with:  safecomms'
    Write-Host 'Windows that were already open (cmd or another terminal) must be closed and opened again first.'
    Write-Host ''
    Write-Host 'To remove it, delete this folder:'
    Write-Host "  Remove-Item -Recurse `"$folder`""
}

Install-SafeComms
