import { spawn } from 'node:child_process'
import { createRequire } from 'node:module'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const require = createRequire(import.meta.url)
const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const rootDir = path.dirname(appDir)
const cliPkg = require('@tailwindcss/cli/package.json')
const tailwindCli = path.join(
  path.dirname(require.resolve('@tailwindcss/cli/package.json')),
  cliPkg.bin.tailwindcss,
)

const children = []
const groupLeaders = new Set()
let stopping = false

function killChildren() {
  for (const child of children) {
    if (child.exitCode !== null || child.signalCode !== null) continue
    if (process.platform === 'win32') {
      spawn('taskkill', ['/pid', String(child.pid), '/T', '/F'], { stdio: 'ignore' })
    } else if (groupLeaders.has(child.pid)) {
      // `go run` spawns a compiled binary; kill the whole process group.
      try {
        process.kill(-child.pid, 'SIGTERM')
      } catch {
        child.kill('SIGTERM')
      }
    } else {
      child.kill('SIGTERM')
    }
  }
}

function stop(code = 0) {
  if (stopping) return
  stopping = true
  killChildren()

  const alive = children.filter((c) => c.exitCode === null && c.signalCode === null)
  const fallback = setTimeout(() => process.exit(code), 2000)
  fallback.unref()
  Promise.all(
    alive.map(
      (child) =>
        new Promise((resolve) => {
          child.once('exit', resolve)
        }),
    ),
  ).then(() => process.exit(code))
}

function start(command, args, cwd, { detached = false } = {}) {
  const child = spawn(command, args, {
    cwd,
    stdio: 'inherit',
    // On POSIX, `go run` needs its own process group so its compiled child is cleaned up too.
    detached: detached && process.platform !== 'win32',
  })
  children.push(child)
  if (child.pid && detached && process.platform !== 'win32') groupLeaders.add(child.pid)
  child.on('exit', (code) => {
    if (!stopping && code !== 0) stop(code ?? 1)
  })
}

process.on('SIGINT', () => stop(130))
process.on('SIGTERM', () => stop(143))
process.on('exit', killChildren)

start(
  process.execPath,
  [
    tailwindCli,
    '-i',
    './assets/input.css',
    '-o',
    './templates/static/tailwind.css',
    '--watch',
  ],
  appDir,
)
start('go', ['run', './app'], rootDir, { detached: true })
