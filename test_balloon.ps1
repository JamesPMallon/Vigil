Write-Host "Testing Balloon Tip Notification..."

Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

$notify = New-Object System.Windows.Forms.NotifyIcon
$notify.Icon = [System.Drawing.SystemIcons]::Error
$notify.BalloonTipIcon = [System.Windows.Forms.ToolTipIcon]::Error
$notify.BalloonTipTitle = 'Domain Down Alert'
$notify.BalloonTipText = 'Domain example.com is not responding.'
$notify.Visible = $true
$notify.ShowBalloonTip(30000)

Write-Host "Notification displayed. Waiting 35 seconds..."
Start-Sleep -Seconds 35
$notify.Dispose()
Write-Host "Done."
