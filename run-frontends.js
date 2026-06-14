#!/usr/bin/env node

/**
 * run-frontends.js
 * 
 * Elegant, zero-dependency Node.js script to run all 5 microfrontends concurrently.
 * Features:
 * - Pre-flight checks: port availability and node_modules verification
 * - Colored output multiplexing with beautifully aligned labels
 * - Robust process group termination (no orphan dev-servers)
 * - Beautiful CLI headers and status updates
 */

const { spawn } = require('child_process');
const path = require('path');
const fs = require('fs');
const net = require('net');

// Microfrontends Configuration
const MFES = [
  { name: 'app-shell',     path: 'frontends/app-shell',     port: 7000, color: '\x1b[36m' }, // Cyan
  { name: 'listings-mfe',  path: 'frontends/listings-mfe',  port: 7001, color: '\x1b[32m' }, // Green
  { name: 'sell-mfe',      path: 'frontends/sell-mfe',      port: 7002, color: '\x1b[33m' }, // Yellow
  { name: 'account-mfe',   path: 'frontends/account-mfe',   port: 7003, color: '\x1b[35m' }, // Magenta
  { name: 'messages-mfe',  path: 'frontends/messages-mfe',  port: 7005, color: '\x1b[34m' }, // Blue
];

const RESET = '\x1b[0m';
const BOLD = '\x1b[1m';
const RED = '\x1b[31m';
const GREEN = '\x1b[32m';
const YELLOW = '\x1b[33m';
const GRAY = '\x1b[90m';

const activeProcesses = [];
let isShuttingDown = false;

// 1. Splash Screen
function printSplash() {
  console.log(`\n${BOLD}${GREEN}================================================================${RESET}`);
  console.log(`${BOLD}${GREEN}   🚀  STARTING ALL MICROFRONTENDS CONCURRENTLY  🚀${RESET}`);
  console.log(`${BOLD}${GREEN}================================================================${RESET}\n`);
  
  console.log(`${BOLD}Target Microfrontends:${RESET}`);
  MFES.forEach(mfe => {
    console.log(`  - ${mfe.color}${mfe.name.padEnd(15)}${RESET} -> http://localhost:${BOLD}${mfe.port}${RESET} ${GRAY}(${mfe.path})${RESET}`);
  });
  console.log(`\n${GRAY}Press Ctrl+C at any time to stop all microfrontends gracefully.${RESET}\n`);
}

// 2. Check if a port is in use
function checkPort(port) {
  return new Promise((resolve) => {
    const server = net.createServer();
    server.once('error', (err) => {
      if (err.code === 'EADDRINUSE') {
        resolve(false);
      } else {
        resolve(true); // Other errors assume port is not blocked by a running web service
      }
    });
    server.once('listening', () => {
      server.close(() => resolve(true));
    });
    server.listen(port, '127.0.0.1');
  });
}

// 3. Pre-flight Checks
async function preflightChecks() {
  console.log(`${BOLD}🔄  Performing pre-flight checks...${RESET}`);
  let ok = true;

  for (const mfe of MFES) {
    const mfeDir = path.resolve(__dirname, mfe.path);
    
    // Check node_modules
    if (!fs.existsSync(path.join(mfeDir, 'node_modules'))) {
      console.error(`${RED}❌  Missing node_modules in ${mfe.name} (${mfe.path})${RESET}`);
      console.error(`${YELLOW}👉  Please run "npm install" or "yarn install" in that folder first.${RESET}\n`);
      ok = false;
    }

    // Check port
    const portFree = await checkPort(mfe.port);
    if (!portFree) {
      console.error(`${RED}❌  Port ${mfe.port} is already in use (required by ${mfe.name})${RESET}`);
      console.error(`${YELLOW}👉  Please stop any process running on port ${mfe.port} first.${RESET}\n`);
      ok = false;
    }
  }

  return ok;
}

// 4. Elegant Line-by-Line Log Multiplexer
function createLogHandler(mfe, isError = false) {
  let buffer = '';
  const prefix = `${mfe.color}[${mfe.name.padEnd(12)}]${RESET} `;
  
  return (data) => {
    buffer += data.toString();
    const lines = buffer.split('\n');
    buffer = lines.pop(); // Keep partial last line in buffer
    
    lines.forEach((line) => {
      if (line.trim()) {
        const stream = isError ? process.stderr : process.stdout;
        stream.write(`${prefix}${line}\n`);
      }
    });
  };
}

// 5. Graceful Termination of Process Groups
function shutdown(signal) {
  if (isShuttingDown) return;
  isShuttingDown = true;

  console.log(`\n\n${BOLD}${RED}⚠️  Received ${signal}. Gracefully stopping all microfrontends...${RESET}`);

  const killPromises = activeProcesses.map(({ mfe, child }) => {
    return new Promise((resolve) => {
      if (child && child.pid) {
        console.log(`${GRAY}Stopping ${mfe.name} (PID: ${child.pid})...${RESET}`);
        
        try {
          // Kill the entire process group (negative PID)
          process.kill(-child.pid, 'SIGINT');
        } catch (e) {
          // Process or process group might already have exited
        }

        // Set a hard timeout to force kill if it doesn't respond
        const forceKillTimeout = setTimeout(() => {
          try {
            process.kill(-child.pid, 'SIGKILL');
          } catch (e) {}
          resolve();
        }, 3000);

        child.on('exit', () => {
          clearTimeout(forceKillTimeout);
          resolve();
        });
      } else {
        resolve();
      }
    });
  });

  Promise.all(killPromises).then(() => {
    console.log(`${BOLD}${GREEN}✅  All microfrontends terminated cleanly. Goodbye!${RESET}\n`);
    process.exit(0);
  });
}

// 6. Spawn Microfrontend
function startMFE(mfe) {
  const mfeDir = path.resolve(__dirname, mfe.path);
  
  console.log(`🚀  Starting ${mfe.color}${mfe.name}${RESET}...`);
  
  // Use npm run dev. On macOS/POSIX systems, we spawn npm directly.
  // We use detached: true to create a new process group so we can clean up child webpack processes properly.
  const child = spawn('npm', ['run', 'dev'], {
    cwd: mfeDir,
    detached: true,
    stdio: ['ignore', 'pipe', 'pipe']
  });

  activeProcesses.push({ mfe, child });

  child.stdout.on('data', createLogHandler(mfe, false));
  child.stderr.on('data', createLogHandler(mfe, true));

  child.on('error', (err) => {
    console.error(`${RED}[System] Error starting ${mfe.name}: ${err.message}${RESET}`);
  });

  child.on('exit', (code, signal) => {
    if (!isShuttingDown) {
      console.log(`\n${RED}⚠️  [${mfe.name}] Process exited unexpectedly with code ${code} (signal: ${signal})${RESET}`);
      // If a crucial app like app-shell crashes, trigger clean exit of others
      if (mfe.name === 'app-shell') {
        console.log(`${RED}[System] Critical app-shell exited. Initiating system shutdown...${RESET}`);
        shutdown('app-shell exit');
      }
    }
  });
}

// 7. Main Runner
async function main() {
  printSplash();

  const preflightOk = await preflightChecks();
  if (!preflightOk) {
    console.error(`${RED}${BOLD}❌  Pre-flight checks failed. Aborting.${RESET}\n`);
    process.exit(1);
  }

  console.log(`${GREEN}✅  Pre-flight checks passed!${RESET}\n`);
  console.log(`${BOLD}🏁  Launching dev servers...${RESET}`);

  // Register signal listeners
  process.on('SIGINT', () => shutdown('SIGINT'));
  process.on('SIGTERM', () => shutdown('SIGTERM'));

  // Start all MFEs
  MFES.forEach(startMFE);
}

main().catch(err => {
  console.error(`${RED}Unhandled runner exception:${RESET}`, err);
  process.exit(1);
});
