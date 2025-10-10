# Test 1: Simple message box
Add-Type -AssemblyName System.Windows.Forms
[System.Windows.Forms.MessageBox]::Show("This is a test notification", "Vigil Test", [System.Windows.Forms.MessageBoxButtons]::OK, [System.Windows.Forms.MessageBoxIcon]::Warning)

# Test 2: System tray notification
Add-Type -AssemblyName System.Windows.Forms
$notify = New-Object System.Windows.Forms.NotifyIcon
$notify.Icon = [System.Drawing.SystemIcons]::Information
$notify.Visible = $true
$notify.ShowBalloonTip(10000, "Domain Down Alert", "Test notification from Vigil", [System.Windows.Forms.ToolTipIcon]::Warning)
Start-Sleep -Seconds 3
$notify.Dispose()
