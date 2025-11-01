# GitShek

Seamlessly switch between multiple Git accounts (GitHub/GitLab) with one CLI. Manage profiles, SSH keys, and Git config securely and fast.

## Vision
- One-command context switching (work, personal, clients)
- Secure storage for tokens and secrets
- Smart detection of the right profile for each repo
- Cross-platform, provider-agnostic foundation

## Features
- Profiles: add/list/use multiple identities
- SSH: generate, upload, verify keys
- Env: export environment vars for CI/CD and shells
- Providers: GitHub (ready), GitLab (stub for now)

## Folder Structure
```
├── cmd/                        # All CLI commands (Cobra)
│   ├── root.go                 # Root command & global flags
│   ├── profile_add.go          # gitshek profile add
│   ├── profile_list.go         # gitshek profile list
│   ├── profile_use.go          # gitshek profile use
│   ├── keygen.go               # gitshek keygen
│   ├── key_upload.go           # gitshek key upload
│   ├── key_verify.go           # gitshek key verify
│   ├── env_detect.go           # gitshek env detect
│   └── env.go                  # gitshek env
│
├── internal/
│   ├── shell/                  # CLI runtime helpers
│   │   ├── runner.go           # System command wrapper
│   │   └── printer.go          # Pretty output
│   │
│   ├── engine/                 # Core logic
│   │   ├── config/
│   │   │   └── manager.go      # YAML config manager (~/.gitshek/config.yml)
│   │   ├── keys/
│   │   │   ├── generator.go    # SSH key generation
│   │   │   └── switcher.go     # SSH key switching
│   │   ├── providers/
│   │   │   ├── github.go       # GitHub API
│   │   │   └── gitlab.go       # GitLab API (stub)
│   │   ├── security/
│   │   │   ├── encrypt.go      # AES-GCM encryption helpers
│   │   │   └── secrets.go      # Secret management (TBD)
│   │   └── system/
│   │       └── logger.go       # Structured logging (TBD)
│   │
│   ├── adapter/                # Bridges/adapters
│   │   ├── mcp/
│   │   │   └── server.go       # MCP adapter (TBD)
│   │   └── gui/
│   │       └── bridge.go       # GUI bridge (TBD)
│   │
│   └── assets/                 # Embedded resources
│       └── default_config.yml  # Default config template (TBD)
│
├── go.mod                      # Go module file
├── go.sum                      # Dependency checksums
├── main.go                     # App entry (exec root command)
└── README.md                   # This doc
```

## Prerequisites
- Go 1.21+
- Git
- GitHub/GitLab Personal Access Token (for API actions)

## Install
```bash
# Clone
git clone https://github.com/yourusername/gitshek.git
cd gitshek

# Build
# Windows
go build -o gitshek.exe .
# macOS/Linux
go build -o gitshek .

# Optional: add to PATH
# macOS/Linux
sudo mv gitshek /usr/local/bin/
# Windows (PowerShell as Admin)
Move-Item gitshek.exe C:\\Windows\\System32\\
```

Or install directly (replace with your module path if different):
```bash
go install github.com/yourusername/gitshek@latest
```

## Quick Start
```bash
# 1) Add a profile
gitshek profile add \
  --name personal \
  --email me@personal.com \
  --username myuser \
  --provider github \
  --token <GITHUB_TOKEN>

# 2) Generate SSH key
gitshek keygen --profile personal --type ed25519 --comment "my-laptop"

# 3) Upload SSH key to provider
gitshek key upload --profile personal --title "Personal Laptop"

# 4) Switch profile
gitshek profile use personal

# 5) Clone with the active identity
git clone git@github.com:myuser/my-repo.git
```

## Commands
- Profiles
  - `gitshek profile add` — create profile
  - `gitshek profile list` — list profiles
  - `gitshek profile use <name>` — activate profile (use `--global` or `--local`)
- Keys
  - `gitshek keygen` — generate SSH keypair
  - `gitshek key upload` — upload public key to provider
  - `gitshek key verify` — verify key/token
- Env
  - `gitshek env detect` — suggest best profile for current repo
  - `gitshek env --format bash|powershell|json` — export env vars

## Configuration
Location: `~/.gitshek/config.yml`
```yaml
config_version: "1.0"
current_profile: personal
profiles:
  - name: personal
    email: me@personal.com
    username: myuser
    provider: github
    token: <encrypted>
    ssh_key: ~/.ssh/id_ed25519_personal
    active: true
  - name: work
    email: me@company.com
    username: workuser
    provider: github
    token: <encrypted>
    ssh_key: ~/.ssh/id_ed25519_work
    active: false
```

## Security
- AES-GCM helpers for encryption (see `internal/engine/security`)
- Secrets masked in output (planned)
- Config and key files created with strict permissions

## Roadmap
- GitLab full support
- Bitbucket provider
- Auto-switch rules per directory
- GUI (Tauri/Electron) + VS Code extension
- GPG key management

## Contributing
1. Fork the repo
2. Create a branch: `git checkout -b feat/awesome`
3. Commit: `git commit -m "feat: add awesome"`
4. Push: `git push origin feat/awesome`
5. Open a PR

## License
MIT. See `LICENSE`.
