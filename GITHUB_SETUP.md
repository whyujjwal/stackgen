# GitHub Setup Guide

## Step 1: Create GitHub Repository

1. Go to https://github.com/new
2. Repository name: `stackgen`
3. Description: `Generate production-ready, AI-friendly project scaffolds in under 2 minutes`
4. Keep it **Public** (so people can easily install via npm/curl)
5. **Do NOT** initialize with README, .gitignore, or license (we already have these)
6. Click "Create repository"

## Step 2: Push Your Code

After creating the repository, run these commands:

```bash
# Add GitHub remote
git remote add origin https://github.com/whyujjwal/stackgen.git

# Push to GitHub
git branch -M main
git push -u origin main
```

## Step 3: Verify

Check your repository at: https://github.com/whyujjwal/stackgen

You should see:
- ✅ All files committed
- ✅ README displaying properly
- ✅ GitHub Actions workflows ready
- ✅ Install script accessible

## Step 4: Test Installation

After pushing, test the installation methods:

### Via curl:
```bash
curl -fsSL https://raw.githubusercontent.com/whyujjwal/stackgen/main/install.sh | bash
```

### Via npx (after publishing to npm):
```bash
npx @whyujjwal/stackgen init test-project
```

## Step 5: Publish to NPM (Optional)

To make it installable via npm:

```bash
# Login to npm (create account at npmjs.com if needed)
npm login

# Publish
npm publish --access public
```

Then users can install with:
```bash
npm install -g @whyujjwal/stackgen
```

## Step 6: Create Release (Optional)

To create downloadable binaries:

1. Build for all platforms:
```bash
make build-all
```

2. Go to: https://github.com/whyujjwal/stackgen/releases/new
3. Tag version: `v1.0.0`
4. Release title: `v1.0.0 - Initial Release`
5. Upload binaries from `dist/` directory
6. Click "Publish release"

## Your Repository URL

**GitHub**: https://github.com/whyujjwal/stackgen

Share this with others! 🎉

## Quick Test

After pushing, test the tool:

```bash
# Clone and test
git clone https://github.com/whyujjwal/stackgen
cd stackgen
make build
./dist/scaffold init test-project
```

## Next Steps

1. Add repository topics on GitHub: `scaffold`, `generator`, `cli`, `react`, `nodejs`, `python`, `fastapi`, `docker`, `ai-friendly`
2. Star your own repo ⭐
3. Share on social media
4. Consider adding:
   - CONTRIBUTING.md
   - CODE_OF_CONDUCT.md
   - More stack templates
   - Tests

Congratulations! Your project is now on GitHub! 🚀
