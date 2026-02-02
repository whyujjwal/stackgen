#!/usr/bin/env node

const fs = require('fs');
const path = require('path');

const BIN_DIR = path.join(__dirname, '..', 'bin');

// Clean up binaries on uninstall
if (fs.existsSync(BIN_DIR)) {
  fs.rmSync(BIN_DIR, { recursive: true, force: true });
  console.log('✅ Scaffold binaries removed');
}
