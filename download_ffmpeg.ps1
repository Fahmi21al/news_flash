$toolsDir = Join-Path $PSScriptRoot "backend\tools"
New-Item -ItemType Directory -Force -Path $toolsDir | Out-Null

Write-Host "Downloading FFmpeg (this may take a minute)..."
$url = "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip"
$zipPath = "$env:TEMP\ffmpeg_dl.zip"
Invoke-WebRequest -Uri $url -OutFile $zipPath -UseBasicParsing
Write-Host "Download complete. Extracting ffmpeg.exe and ffprobe.exe..."

Add-Type -AssemblyName System.IO.Compression.FileSystem
$zip = [System.IO.Compression.ZipFile]::OpenRead($zipPath)
foreach ($entry in $zip.Entries) {
    if ($entry.Name -eq "ffmpeg.exe" -or $entry.Name -eq "ffprobe.exe") {
        Write-Host "Extracting $($entry.Name) ..."
        $destPath = Join-Path $toolsDir $entry.Name
        [System.IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $destPath, $true)
        Write-Host "  -> $destPath"
    }
}
$zip.Dispose()
Remove-Item $zipPath -Force

Write-Host ""
Write-Host "Done! Files in backend\tools:"
Get-ChildItem $toolsDir | Format-Table Name, Length
