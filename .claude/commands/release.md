# Release

Create and tag a new release version.

## Usage

```
/release [version]
```

- `version` (optional): Explicit version like `v1.2.3`, or bump type: `major`, `minor`, `patch`
- If omitted, defaults to `patch` bump

## Instructions

1. First, check for uncommitted changes:
   ```bash
   git status --porcelain
   ```
   If there are uncommitted changes, warn the user and ask if they want to proceed.

2. Get the latest tag to determine current version:
   ```bash
   git describe --tags --abbrev=0 2>/dev/null || echo "v0.0.0"
   ```

3. Determine the new version:
   - If user specified explicit version (e.g., `v1.2.3`), use that
   - If user specified `major`, `minor`, or `patch`, bump accordingly
   - If no argument, default to `patch` bump
   - Version format: `vMAJOR.MINOR.PATCH`

4. Confirm with user before creating the tag:
   - Show current version
   - Show new version
   - Ask for confirmation

5. Create the annotated tag:
   ```bash
   git tag -a <version> -m "Release <version>"
   ```

6. Show success message with the new tag

7. Ask if user wants to push the tag:
   ```bash
   git push origin <version>
   ```

## Examples

```bash
# Patch bump (v1.0.0 -> v1.0.1)
/release

# Minor bump (v1.0.0 -> v1.1.0)
/release minor

# Major bump (v1.0.0 -> v2.0.0)
/release major

# Explicit version
/release v2.0.0-beta.1
```
