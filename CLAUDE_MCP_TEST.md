# Testing GitShek MCP with Claude Desktop

## Status ✅
Your GitShek MCP server is fully configured and ready to use!

## Your Profiles
```
✅ personal (Active)
   Email: pandeyabhishek1518@gmail.com
   SSH Key: C:\Users\Abhishek Pandey\.ssh\test-key

  work
   Email: work@company.com
   SSH Key: C:\Users\Abhishek Pandey\.ssh\work-key
```

## Quick Test Steps

### 1. Start Claude Desktop
- Search for "Claude" in Windows Start Menu
- OR download from: https://claude.ai/download

### 2. Restart Claude (Important!)
- Close Claude completely (not just minimize)
- Wait 2 seconds
- Reopen Claude

### 3. Test the MCP Connection
In a Claude conversation, try these commands:

**Test 1 - List Profiles:**
```
Show me all my GitShek profiles
```

Claude should respond with your profiles (personal and work).

**Test 2 - Switch Profile:**
```
Switch me to the work profile
```

**Test 3 - List Repos:**
```
List my GitHub repositories using gitshek
```

## Troubleshooting

### Claude doesn't show GitShek tools
1. Check config file: `%APPDATA%\Claude\claude_desktop_config.json`
2. Verify it contains:
```json
{
  "mcpServers": {
    "gitshek": {
      "command": "gitshek",
      "args": ["mcp-server"]
    }
  }
}
```
3. **Restart Claude completely** (not just refresh)
4. Look for "🔧 Tools" section - you should see GitShek tools

### "gitshek command not found"
This shouldn't happen since gitshek is in your PATH, but if it does:
1. Open PowerShell as Admin
2. Run: `$env:PATH` and verify `C:\Users\Abhishek Pandey\Documents\gitshek` is listed
3. If not, PATH changes haven't taken effect - restart your computer

### MCP Server Issues
Test manually in PowerShell:
```powershell
$env:PATH += ";C:\Users\Abhishek Pandey\Documents\gitshek"
gitshek mcp-server
```

You should see: "🚀 Starting GitShek MCP server..."

## What You Can Do

Once connected, ask Claude to:
- ✅ List all your profiles
- ✅ Switch between profiles
- ✅ Generate SSH keys
- ✅ Upload SSH keys to GitHub
- ✅ Verify SSH keys
- ✅ List your repositories
- ✅ Authenticate with GitHub

## Next Steps

1. Open Claude now
2. Restart it completely
3. Ask: "Show me my GitShek profiles"
4. Share any issues you encounter

Enjoy using GitShek with Claude! 🚀
