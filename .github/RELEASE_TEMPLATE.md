# Release Template for TAI (TerminalAI)

This document provides the standard format and process for creating TAI releases.

## 🚀 Release Format Template

### Release Title Format
```
TAI v{VERSION} - {RELEASE_NAME}
```

**Examples:**
- `TAI v0.1.0 - Real AI Integration`
- `TAI v0.2.0 - Session Management & Streaming`
- `TAI v1.0.0 - Production Ready`

### Release Description Template

```markdown
# 🎉 TAI v{VERSION} - {RELEASE_NAME}

> **Release Date:** {DATE}
> **Compatibility:** Go 1.21+, Linux/macOS/Windows
> **Breaking Changes:** {Yes/No}

## 📖 Overview

{Brief description of what this release brings - 2-3 sentences}

## ✨ What's New

### 🚀 Major Features
- **{Feature Name}**: {Brief description}
- **{Feature Name}**: {Brief description}

### 🔧 Improvements
- {Improvement description}
- {Improvement description}

### 🐛 Bug Fixes
- Fixed {issue description} ([#{ISSUE_NUMBER}](https://github.com/ahur-system/tai/issues/{ISSUE_NUMBER}))
- Resolved {issue description} ([#{ISSUE_NUMBER}](https://github.com/ahur-system/tai/issues/{ISSUE_NUMBER}))

### 🔌 Provider Updates
{If applicable - updates to AI provider integrations}
- **OpenAI**: {Updates}
- **Anthropic**: {Updates}
- **OpenRouter**: {Updates}
- **Ollama**: {Updates}

## 🔄 Breaking Changes
{If any breaking changes exist, list them here with migration instructions}

**⚠️ Action Required:**
- {Migration step 1}
- {Migration step 2}

**Migration Example:**
```bash
# Old way (v{OLD_VERSION})
tai config set provider openai

# New way (v{NEW_VERSION})
tai profiles create default openai gpt-4
tai profiles switch default
```

## 📦 Installation & Upgrade

### Quick Install
```bash
# Linux/macOS
curl -L https://github.com/ahur-system/tai/releases/download/v{VERSION}/tai-{VERSION}-{OS}-{ARCH} -o tai
chmod +x tai
sudo mv tai /usr/local/bin/

# Or download from GitHub releases
```

### Upgrade from Previous Version
```bash
# Backup your configuration (recommended)
cp ~/.config/ahur-system/tai/config.yaml ~/.config/ahur-system/tai/config.yaml.backup

# Download and install new version
{Installation commands}

# Verify upgrade
tai version
```

## 🧪 What's Been Tested

### ✅ Platform Testing
- [x] Linux (Ubuntu 22.04, Fedora 39, Arch Linux)
- [x] macOS (13.0+, Intel & Apple Silicon)
- [x] Windows (10, 11)

### ✅ Provider Testing
- [x] OpenAI (GPT-4, GPT-3.5-turbo)
- [x] Anthropic (Claude-3 Opus, Sonnet, Haiku)
- [x] OpenRouter (Multiple providers)
- [x] Ollama (Local models)

### ✅ Feature Testing
- [x] Interactive chat mode
- [x] One-time questions (`tai ask`)
- [x] Configuration management
- [x] Provider switching
- [x] Connection testing
- [x] Error handling

## 📊 Performance Metrics

| Metric | v{PREVIOUS_VERSION} | v{VERSION} | Improvement |
|--------|---------------------|------------|-------------|
| Binary Size | {SIZE} MB | {SIZE} MB | {CHANGE} |
| Cold Start | {TIME} ms | {TIME} ms | {CHANGE} |
| Memory Usage | {SIZE} MB | {SIZE} MB | {CHANGE} |
| Response Time | {TIME} ms | {TIME} ms | {CHANGE} |

## 🎯 Usage Examples

### New Feature Showcase
```bash
# Example of new feature in action
tai {new-command} --{new-flag} value
# Expected output...
```

### Updated Workflow
```bash
# Updated way to accomplish common tasks
tai {updated-command}
# New improved output...
```

## 🐛 Known Issues

{List any known issues or limitations in this release}

- Issue description ([#{ISSUE_NUMBER}](https://github.com/ahur-system/tai/issues/{ISSUE_NUMBER})) - *Workaround: {workaround}*
- Issue description - *Fix planned for v{NEXT_VERSION}*

## 🗺️ What's Next

### Coming in v{NEXT_VERSION}
- {Planned feature 1}
- {Planned feature 2}
- {Planned improvement 1}

### Long-term Roadmap
- **v{NEXT_MAJOR}.0**: {Major milestone}
- **Future**: {Long-term goals}

## 🤝 Contributors

Special thanks to everyone who contributed to this release:

{List contributors - can be automated from git log}
- [@{USERNAME}](https://github.com/{USERNAME}) - {Contribution}
- [@{USERNAME}](https://github.com/{USERNAME}) - {Contribution}

### 📈 Community Stats
- **Total Contributors**: {NUMBER}
- **Issues Closed**: {NUMBER}
- **Pull Requests Merged**: {NUMBER}
- **Lines of Code**: {NUMBER}

## 💬 Feedback & Support

We'd love to hear from you!

- **Issues**: [Report bugs or request features](https://github.com/ahur-system/tai/issues)
- **Discussions**: [Join the community](https://github.com/ahur-system/tai/discussions)
- **Email**: {SUPPORT_EMAIL} for security issues

## 📥 Download Links

### Pre-compiled Binaries

| Platform | Architecture | Download Link |
|----------|-------------|---------------|
| Linux | x64 | [tai-{VERSION}-linux-amd64](https://github.com/ahur-system/tai/releases/download/v{VERSION}/tai-{VERSION}-linux-amd64) |
| Linux | ARM64 | [tai-{VERSION}-linux-arm64](https://github.com/ahur-system/tai/releases/download/v{VERSION}/tai-{VERSION}-linux-arm64) |
| macOS | Intel | [tai-{VERSION}-darwin-amd64](https://github.com/ahur-system/tai/releases/download/v{VERSION}/tai-{VERSION}-darwin-amd64) |
| macOS | Apple Silicon | [tai-{VERSION}-darwin-arm64](https://github.com/ahur-system/tai/releases/download/v{VERSION}/tai-{VERSION}-darwin-arm64) |
| Windows | x64 | [tai-{VERSION}-windows-amd64.exe](https://github.com/ahur-system/tai/releases/download/v{VERSION}/tai-{VERSION}-windows-amd64.exe) |

### Package Managers
```bash
# Coming soon
brew install ahur-system/tap/tai
choco install tai
```

### Source Code
- **Source ZIP**: [Source code (zip)](https://github.com/ahur-system/tai/archive/v{VERSION}.zip)
- **Source TAR.GZ**: [Source code (tar.gz)](https://github.com/ahur-system/tai/archive/v{VERSION}.tar.gz)

## 🔍 Verification

### Binary Checksums
```
# SHA256 checksums for verification
{CHECKSUM}  tai-{VERSION}-linux-amd64
{CHECKSUM}  tai-{VERSION}-linux-arm64
{CHECKSUM}  tai-{VERSION}-darwin-amd64
{CHECKSUM}  tai-{VERSION}-darwin-arm64
{CHECKSUM}  tai-{VERSION}-windows-amd64.exe
```

### Verification Commands
```bash
# Verify download
sha256sum tai-{VERSION}-{OS}-{ARCH}

# Verify installation
./tai version
./tai --help
```

---

**Happy AI-assisted terminal work!** 🚀🤖

*This release was crafted with ❤️ by the TAI team and community contributors.*