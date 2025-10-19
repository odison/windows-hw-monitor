# LibreHardwareMonitor Installation Script

Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  LibreHardwareMonitor Setup Wizard" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""

# Check if running as Administrator
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)

if (-not $isAdmin) {
    Write-Host "WARNING: Not running as Administrator" -ForegroundColor Yellow
    Write-Host "LibreHardwareMonitor requires Administrator privileges to access hardware sensors" -ForegroundColor Yellow
    Write-Host ""
}

# Check if already running
$lhmProcess = Get-Process -Name "LibreHardwareMonitor" -ErrorAction SilentlyContinue

if ($lhmProcess) {
    Write-Host "LibreHardwareMonitor is already running!" -ForegroundColor Green
    Write-Host ""
    
    # Test WMI interface
    Write-Host "Testing WMI interface..." -ForegroundColor Cyan
    try {
        $sensors = Get-WmiObject -Namespace "root/LibreHardwareMonitor" -Class Sensor -ErrorAction Stop | Where-Object {$_.SensorType -eq "Temperature"} | Select-Object -First 10
        
        if ($sensors) {
            Write-Host "WMI interface is working!" -ForegroundColor Green
            Write-Host ""
            Write-Host "Detected temperature sensors:" -ForegroundColor Cyan
            foreach ($sensor in $sensors) {
                Write-Host "  - $($sensor.Name): $($sensor.Value) C (Parent: $($sensor.Parent))" -ForegroundColor White
            }
            Write-Host ""
            Write-Host "Configuration complete! You can now run hw-monitor.exe to get real temperatures" -ForegroundColor Green
        } else {
            Write-Host "No temperature sensors detected" -ForegroundColor Yellow
        }
    } catch {
        Write-Host "WMI interface test failed: $($_.Exception.Message)" -ForegroundColor Red
        Write-Host "Please try restarting LibreHardwareMonitor with Administrator privileges" -ForegroundColor Yellow
    }
    
    Write-Host ""
    Write-Host "Press any key to exit..."
    $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
    exit
}

Write-Host "LibreHardwareMonitor is not running" -ForegroundColor Yellow
Write-Host ""

# Download instructions
$releaseUrl = "https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases/latest"

Write-Host "Please follow these steps:" -ForegroundColor Yellow
Write-Host ""
Write-Host "1. Visit: $releaseUrl" -ForegroundColor White
Write-Host "2. Download 'LibreHardwareMonitor-net472.zip' or latest version" -ForegroundColor White
Write-Host "3. Extract to any directory (Recommended: C:\Program Files\LibreHardwareMonitor)" -ForegroundColor White
Write-Host "4. Right-click 'LibreHardwareMonitor.exe' -> 'Run as Administrator'" -ForegroundColor White
Write-Host "5. Once running, execute this script again to verify" -ForegroundColor White
Write-Host ""

# Ask to open browser
$openBrowser = Read-Host "Open browser now to download? (Y/N)"

if ($openBrowser -eq "Y" -or $openBrowser -eq "y") {
    Start-Process $releaseUrl
    Write-Host ""
    Write-Host "Browser opened" -ForegroundColor Green
}

Write-Host ""
Write-Host "After downloading and running LibreHardwareMonitor, run this script again" -ForegroundColor Cyan
Write-Host ""
Write-Host "Press any key to exit..."
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")

