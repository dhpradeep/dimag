# Git Workflow Guide for Dimag

This guide covers the complete Git workflow for maintaining, and releasing dimag.


## Development Workflow

### Feature Development
```bash
# Create a new feature branch
git checkout -b feature/new-feature

# Make your changes
# ... edit files ...

# Stage changes
git add .

# Commit with descriptive message
git commit -m "feat: add new feature description"

# Push feature branch
git push origin feature/new-feature

# Create Pull Request on GitHub
# Then merge to main
```

### Bug Fixes
```bash
# Create bugfix branch
git checkout -b bugfix/fix-description

# Fix the bug
# ... edit files ...

# Commit
git add .
git commit -m "fix: resolve issue with command parsing"

# Push and create PR
git push origin bugfix/fix-description
```

## Commit Message Convention

Follow conventional commits for clear history:

- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `style:` - Code style changes (formatting, etc.)
- `refactor:` - Code refactoring
- `test:` - Adding tests
- `chore:` - Maintenance tasks

Examples:
```bash
git commit -m "feat: add shell completion support"
git commit -m "fix: correct command reindexing after deletion"
git commit -m "docs: update installation instructions"
git commit -m "refactor: simplify command parsing logic"
```

## Version Management & Releases

### Semantic Versioning
dimag follows semantic versioning (SemVer):
- **MAJOR.MINOR.PATCH** (e.g., 1.0.0)
- **MAJOR**: Breaking changes
- **MINOR**: New features (backwards compatible)
- **PATCH**: Bug fixes

### Creating a Release

#### 1. Update Version (if needed)
```bash
# Update version in go.mod, Makefile, etc.
# Commit version changes
git add .
git commit -m "chore: bump version to 1.0.1"
```

#### 2. Create and Push Tag
```bash
# Create annotated tag
git tag -a v1.0.0 -m "Release v1.0.0 - Initial stable release"

# For subsequent releases
git tag -a v1.0.1 -m "Release v1.0.1 - Bug fixes and improvements"
git tag -a v1.1.0 -m "Release v1.1.0 - Add ls alias and rm command"
git tag -a v2.0.0 -m "Release v2.0.0 - Breaking changes in API"

# Push tag to GitHub (triggers release workflow)
git push origin v1.0.0
```

#### 3. GitHub Actions Automatic Release
Once you push a tag starting with 'v', GitHub Actions will:
1. Build binaries for all platforms
2. Create a GitHub release
3. Attach compiled binaries
4. Generate release notes

### Managing Tags

#### List Tags
```bash
# List all tags
git tag

# List tags with messages
git tag -n

# Show specific tag details
git show v1.0.0
```

#### Delete Tags (if needed)
```bash
# Delete local tag
git tag -d v1.0.0

# Delete remote tag
git push origin --delete v1.0.0
```

#### Checkout Specific Version
```bash
# Checkout a specific tagged version
git checkout v1.0.0

# Return to main branch
git checkout main
```

## Common Git Commands

### Daily Workflow
```bash
# Check status
git status

# View changes
git diff

# View commit history
git log --oneline --graph

# Pull latest changes
git pull origin main

# Stash changes temporarily
git stash
git stash pop
```

### Branch Management
```bash
# List branches
git branch -a

# Switch branches
git checkout branch-name

# Delete local branch
git branch -d branch-name

# Delete remote branch
git push origin --delete branch-name
```

### Syncing Fork (for contributors)
```bash
# Add upstream remote
git remote add upstream https://github.com/dhpradeep/dimag.git

# Fetch upstream changes
git fetch upstream

# Merge upstream changes
git checkout main
git merge upstream/main

# Push to your fork
git push origin main
```

## Release Checklist

Before creating a new release:

- [ ] All tests pass: `go test ./...`
- [ ] Code is formatted: `go fmt ./...`
- [ ] Build works: `go build -o dimag main.go`
- [ ] README is updated with new features
- [ ] CHANGELOG updated (if maintaining one)
- [ ] Version numbers updated in:
  - [ ] Makefile
  - [ ] install.sh (if version is mentioned)
  - [ ] README.md (if version is shown)

### Release Steps
1. **Commit all changes**
   ```bash
   git add .
   git commit -m "chore: prepare for v1.0.1 release"
   git push origin main
   ```

2. **Create and push tag**
   ```bash
   git tag -a v1.0.1 -m "Release v1.0.1 - Bug fixes and improvements"
   git push origin v1.0.1
   ```

3. **Verify GitHub Actions**
   - Go to https://github.com/dhpradeep/dimag/actions
   - Confirm release workflow runs successfully

4. **Check Release**
   - Go to https://github.com/dhpradeep/dimag/releases
   - Verify binaries are attached
   - Edit release notes if needed

## Hotfix Workflow

For urgent production fixes:

```bash
# Create hotfix from main
git checkout main
git pull origin main
git checkout -b hotfix/critical-fix

# Make fix
# ... fix code ...

# Commit and push
git add .
git commit -m "fix: critical issue in command parsing"
git push origin hotfix/critical-fix

# Merge to main quickly (via PR or directly)
git checkout main
git merge hotfix/critical-fix
git push origin main

# Tag as patch release
git tag -a v1.0.2 -m "Release v1.0.2 - Critical hotfix"
git push origin v1.0.2
```

## Example Full Release Flow

Here's a complete example of releasing version 1.1.0 with new features:

```bash
# 1. Ensure you're on main and up to date
git checkout main
git pull origin main

# 2. Create feature branch
git checkout -b feature/add-export-command

# 3. Develop feature
# ... make changes ...

# 4. Commit changes
git add .
git commit -m "feat: add export command for backing up commands"

# 5. Push and merge (via PR)
git push origin feature/add-export-command
# ... create and merge PR on GitHub ...

# 6. Update main
git checkout main
git pull origin main

# 7. Update version numbers if needed
# Edit Makefile, etc.
git add .
git commit -m "chore: bump version to 1.1.0"

# 8. Create release tag
git tag -a v1.1.0 -m "Release v1.1.0

New Features:
- Add export command for backing up saved commands
- Add import command for restoring commands

Improvements:
- Better error messages
- Performance optimizations"

# 9. Push everything
git push origin main
git push origin v1.1.0

# 10. Monitor release
# Check GitHub Actions and releases page
```

## Troubleshooting

### Fix Wrong Commit Message
```bash
# For last commit only
git commit --amend -m "New correct message"

# If already pushed, force push (careful!)
git push --force origin branch-name
```

### Undo Last Commit
```bash
# Keep changes
git reset --soft HEAD~1

# Discard changes
git reset --hard HEAD~1
```

### Clean Up Repository
```bash
# Remove untracked files
git clean -fd

# Reset to match remote
git fetch origin
git reset --hard origin/main
```

## Best Practices

1. **Always pull before pushing**
   ```bash
   git pull origin main
   git push origin main
   ```

2. **Use meaningful commit messages**
   - Be descriptive
   - Reference issue numbers: `fix: resolve memory leak (#42)`

3. **Keep commits atomic**
   - One feature/fix per commit
   - Makes reverting easier

4. **Test before tagging**
   - Run all tests
   - Build the binary
   - Test manually

5. **Document breaking changes**
   - In commit messages
   - In release notes
   - Update README

6. **Use signed commits (optional)**
   ```bash
   # Configure GPG signing
   git config --global user.signingkey YOUR_KEY_ID
   git config --global commit.gpgsign true
   ```

## Quick Reference

| Command | Description |
|---------|-------------|
| `git tag -a v1.0.0 -m "Message"` | Create release tag |
| `git push origin v1.0.0` | Push tag (triggers release) |
| `git tag` | List all tags |
| `git tag -d v1.0.0` | Delete local tag |
| `git push origin --delete v1.0.0` | Delete remote tag |
| `git show v1.0.0` | Show tag details |
| `git checkout v1.0.0` | Checkout specific version |
| `git log --oneline --graph` | View commit graph |
| `git fetch --tags` | Fetch all tags from remote |

---

Remember: Tags starting with 'v' (like v1.0.0) will trigger the GitHub Actions workflow to create automatic releases with compiled binaries!