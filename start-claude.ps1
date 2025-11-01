# Script to start Claude Desktop (restarts it to load MCP config)

Write-Host "🚀 Starting Claude Desktop with GitShek MCP..." -ForegroundColor Green
Write-Host "`nStep 1: Closing existing Claude instances..." -ForegroundColor Cyan

# Kill any existing Claude processes
Get-Process Claude -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 2

Write-Host "✅ Claude closed" -ForegroundColor Green
Write-Host "`nStep 2: Starting Claude Desktop..." -ForegroundColor Cyan

# Find and start Claude
$claudePath = "$env:LOCALAPPDATA\Programs\Claude\Claude.exe"

if (Test-Path $claudePath) {
    Start-Process $claudePath
    Write-Host "✅ Claude started!" -ForegroundColor Green
    Write-Host "`n📝 Instructions:" -ForegroundColor Yellow
    Write-Host "  1. Wait for Claude to fully load (30 seconds)" -ForegroundColor Gray
    Write-Host "  2. In a new conversation, ask: 'Show me my GitShek profiles'" -ForegroundColor Gray
    Write-Host "  3. Claude should use the gitshek-profile-list tool" -ForegroundColor Gray
} else {
    Write-Host "⚠️  Claude not found at: $claudePath" -ForegroundColor Yellow
    Write-Host "Please download Claude from: https://claude.ai/download" -ForegroundColor Yellow
}

Write-Host "`n💡 Note: Claude MCP servers load on startup." -ForegroundColor Yellow
Write-Host "Config file: %APPDATA%\Claude\claude_desktop_config.json" -ForegroundColor Gray
