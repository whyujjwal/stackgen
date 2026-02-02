#!/usr/bin/env node

const https = require('https');
const fs = require('fs');
const path = require('path');
const os = require('os');
const { execSync } = require('child_process');

const REPO = 'whyujjwal/project-scaffold-agent';
const BIN_DIR = path.join(__dirname, '..', 'bin');

// Determine platform and architecture
const platform = os.platform();
const arch = os.arch();

// Map Node.js naming to Go naming
const archMap = {
  'x64': 'amd64',
  'arm64': 'arm64',
};

const platformMap = {
  'darwin': 'darwin',
  'linux': 'linux',
  'win32': 'windows',
};

const goPlatform = platformMap[platform];
const goArch = archMap[arch];

if (!goPlatform || !goArch) {
  console.error(`❌ Unsupported platform: ${platform} ${arch}`);
  process.exit(1);
}

const binaryName = platform === 'win32' ? 'scaffold.exe' : 'scaffold';
const binaryPath = path.join(BIN_DIR, binaryName);

// Check if binary already exists
if (fs.existsSync(binaryPath)) {
  console.log('✅ Scaffold binary already installed');
  process.exit(0);
}

console.log('📦 Installing Project Scaffold Agent...');
console.log(`Platform: ${goPlatform}_${goArch}`);

// Create bin directory
if (!fs.existsSync(BIN_DIR)) {
  fs.mkdirSync(BIN_DIR, { recursive: true });
}

// Fetch latest release
function getLatestRelease() {
  return new Promise((resolve, reject) => {
    const options = {
      hostname: 'api.github.com',
      path: `/repos/${REPO}/releases/latest`,
      headers: {
        'User-Agent': 'scaffold-installer',
      },
    };

    https.get(options, (res) => {
      let data = '';
      res.on('data', (chunk) => { data += chunk; });
      res.on('end', () => {
        try {
          const release = JSON.parse(data);
          resolve(release.tag_name);
        } catch (err) {
          reject(err);
        }
      });
    }).on('error', reject);
  });
}

// Download binary
function downloadBinary(version) {
  return new Promise((resolve, reject) => {
    const downloadUrl = `https://github.com/${REPO}/releases/download/${version}/scaffold_${goPlatform}_${goArch}${platform === 'win32' ? '.exe' : ''}`;

    console.log(`Downloading from: ${downloadUrl}`);

    const file = fs.createWriteStream(binaryPath);

    https.get(downloadUrl, (response) => {
      if (response.statusCode === 302 || response.statusCode === 301) {
        // Follow redirect
        https.get(response.headers.location, (redirectRes) => {
          redirectRes.pipe(file);
          file.on('finish', () => {
            file.close();
            resolve();
          });
        }).on('error', reject);
      } else {
        response.pipe(file);
        file.on('finish', () => {
          file.close();
          resolve();
        });
      }
    }).on('error', (err) => {
      fs.unlink(binaryPath, () => {}); // Delete the file on error
      reject(err);
    });
  });
}

// Main installation flow
(async () => {
  try {
    const version = await getLatestRelease();
    console.log(`Latest version: ${version}`);

    await downloadBinary(version);

    // Make executable (Unix-like systems)
    if (platform !== 'win32') {
      fs.chmodSync(binaryPath, '755');
    }

    console.log('✅ Project Scaffold Agent installed successfully!');
    console.log('');
    console.log('Run "npx scaffold init" or "scaffold init" to create your first project');
  } catch (err) {
    console.error('❌ Installation failed:', err.message);
    console.log('');
    console.log('You can also install manually:');
    console.log('  curl -fsSL https://raw.githubusercontent.com/whyujjwal/project-scaffold-agent/main/install.sh | bash');
    process.exit(1);
  }
})();
