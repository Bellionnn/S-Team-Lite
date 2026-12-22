import { spawn, ChildProcess } from 'node:child_process'
import * as path from 'node:path'

// ANSI Escape Codes
const ESC = '\x1b'
const RESET = `${ESC}[0m`
const BOLD = `${ESC}[1m`
const DIM = `${ESC}[2m`
const CLEAR_SCREEN = `${ESC}[2J${ESC}[H`
const ALT_BUFFER_ON = `${ESC}[?1049h`
const ALT_BUFFER_OFF = `${ESC}[?1049l`
const CURSOR_HIDE = `${ESC}[?25l`
const CURSOR_SHOW = `${ESC}[?25h`

// GS Game Store Palette
const GS_FOREST_BG = `${ESC}[48;2;15;61;46m`
const GS_BURGUNDY = `${ESC}[38;2;107;31;51m`
const GS_BURGUNDY_BG = `${ESC}[48;2;107;31;51m`
const GS_SAGE = `${ESC}[38;2;143;191;164m`
const GS_CREAM = `${ESC}[38;2;242;232;213m`
const GS_CHARCOAL_BG = `${ESC}[48;2;42;43;46m`

const WHITE_TEXT = GS_CREAM
const FG_GREEN = GS_SAGE
const FG_RED = GS_BURGUNDY
const FG_YELLOW = GS_CREAM
const FG_CYAN = GS_SAGE
const FG_GRAY = `${ESC}[38;2;143;191;164m`
const FG_WHITE = GS_CREAM
interface Service {
  id: 'backend' | 'frontend'
  name: string
  dir: string
  cmd: string
  color: string
  port: number
  status: 'STOPPED' | 'STARTING' | 'RUNNING' | 'CRASHED'
  process: ChildProcess | null
  logs: string[]
  scrollOffset: number
  autoScroll: boolean
}

const rootDir = process.cwd()

const services: Record<'backend' | 'frontend', Service> = {
  backend: {
    id: 'backend',
    name: 'BACKEND (Golang Gin + Air)',
    dir: path.join(rootDir, 'backend'),
    cmd: 'air',
    color: GS_SAGE,
    port: 8080,
    status: 'STARTING',
    process: null,
    logs: [],
    scrollOffset: 0,
    autoScroll: true
  },
  frontend: {
    id: 'frontend',
    name: 'FRONTEND (Nuxt 3 + Bun)',
    dir: path.join(rootDir, 'frontend'),
    cmd: 'bun run dev',
    color: GS_CREAM,
    port: 3000,
    status: 'STARTING',
    process: null,
    logs: [],
    scrollOffset: 0,
    autoScroll: true
  }
}

let activePane: 'backend' | 'frontend' = 'backend'
let viewMode: 'split-h' | 'split-v' | 'full' = 'split-h'
let showHelp = false
let isExiting = false
let renderScheduled = false

// Bersihkan ANSI code untuk menghitung panjang karakter sebenarnya di layar
function stripAnsi(str: string): string {
  return str.replace(/\x1b\[[0-9;]*[a-zA-Z]/g, '').replace(/\r/g, '')
}

function truncateString(str: string, maxLen: number): string {
  const visible = stripAnsi(str)
  if (visible.length <= maxLen) return str
  let count = 0
  let res = ''
  let inEscape = false
  for (let i = 0; i < str.length; i++) {
    if (str[i] === '\x1b') {
      inEscape = true
    }
    if (inEscape) {
      res += str[i]
      if (str[i].match(/[a-zA-Z]/)) {
        inEscape = false
      }
    } else {
      if (count >= maxLen) break
      res += str[i]
      count++
    }
  }
  return res + RESET
}

function addLog(serviceId: 'backend' | 'frontend', text: string) {
  const svc = services[serviceId]
  const rawLines = text.split('\n')
  for (const rawLine of rawLines) {
    if (rawLine === '' && rawLines.length === 1) continue
    const line = rawLine.replace(/\r/g, '')
    svc.logs.push(line)
    if (svc.logs.length > 2000) {
      svc.logs.shift()
    }
  }
  if (svc.autoScroll) {
    svc.scrollOffset = 0
  }
  scheduleRender()
}

function scheduleRender() {
  if (renderScheduled || isExiting) return
  renderScheduled = true
  setImmediate(() => {
    renderScheduled = false
    renderScreen()
  })
}

function startService(serviceId: 'backend' | 'frontend') {
  const svc = services[serviceId]
  if (svc.process) {
    try {
      svc.process.kill('SIGTERM')
    } catch {}
  }

  svc.status = 'STARTING'
  addLog(serviceId, `${svc.color}[TUI] Memulai ${svc.name}...${RESET}`)

  const proc = spawn(svc.cmd, {
    cwd: svc.dir,
    shell: true,
    env: {
      ...process.env,
      FORCE_COLOR: '1',
      COLORTERM: 'truecolor',
      PORT: String(svc.port)
    }
  })

  svc.process = proc

  proc.stdout?.on('data', (data) => {
    addLog(serviceId, data.toString())
  })

  proc.stderr?.on('data', (data) => {
    addLog(serviceId, data.toString())
  })

  proc.on('close', (code) => {
    if (!isExiting) {
      svc.status = code === 0 ? 'STOPPED' : 'CRASHED'
      addLog(serviceId, `${FG_RED}[TUI] ${svc.name} berhenti dengan kode ${code}${RESET}`)
      scheduleRender()
    }
  })

  proc.on('error', (err) => {
    svc.status = 'CRASHED'
    addLog(serviceId, `${FG_RED}[TUI] Error menjalankan ${svc.name}: ${err.message}${RESET}`)
    scheduleRender()
  })
}

async function checkHealth() {
  if (isExiting) return
  try {
    const res = await fetch('http://localhost:8080/api/slides', { signal: AbortSignal.timeout(800) })
    if (res.ok) {
      services.backend.status = 'RUNNING'
    }
  } catch {}

  try {
    const res = await fetch('http://127.0.0.1:3000', { signal: AbortSignal.timeout(800) })
    if (res.ok) {
      services.frontend.status = 'RUNNING'
    }
  } catch {}
  scheduleRender()
}

function cleanupAndExit() {
  if (isExiting) return
  isExiting = true

  process.stdout.write(CURSOR_SHOW + ALT_BUFFER_OFF + RESET)

  // Kill child process trees (Windows compatible)
  for (const key of ['backend', 'frontend'] as const) {
    const proc = services[key].process
    if (proc?.pid) {
      try {
        spawn('taskkill', ['/PID', String(proc.pid), '/T', '/F'], {
          stdio: 'ignore',
          windowsHide: true
        })
      } catch {}
    }
  }

  console.log('\n[GS] Game Store Dev TUI telah ditutup dengan aman. Sampai jumpa!\n')
  process.exit(0)
}

function renderScreen() {
  if (isExiting) return

  const cols = process.stdout.columns || 120
  const rows = process.stdout.rows || 30

  const isHorizontalSplit = viewMode === 'split-h' || (viewMode !== 'full' && cols >= 110)

  let buf = `${ESC}[H` // Pindahkan kursor ke 1,1 tanpa kedip

  // 1. Header Bar GS Game Store
    const title = `  [GS] GAME STORE  `
  const backStatus = services.backend.status === 'RUNNING'
    ? `${FG_GREEN}● Go Gin (:8080) [ONLINE]${RESET}`
    : `${FG_YELLOW}● Go Gin (:8080) [${services.backend.status}]${RESET}`
  const frontStatus = services.frontend.status === 'RUNNING'
    ? `${FG_GREEN}● Nuxt (:3000) [ONLINE]${RESET}`
    : `${FG_YELLOW}● Nuxt (:3000) [${services.frontend.status}]${RESET}`

  const headerLeft = `${GS_FOREST_BG}${WHITE_TEXT}${BOLD}${title}${RESET}  ${backStatus}   ${frontStatus}`
  const headerRight = `${FG_GRAY}[?] Bantuan | [v] ${viewMode} | [Tab] Switch${RESET}`

  const leftLen = stripAnsi(headerLeft).length
  const rightLen = stripAnsi(headerRight).length
  const padLen = Math.max(0, cols - leftLen - rightLen)

  buf += `${headerLeft}${' '.repeat(padLen)}${headerRight}\n`

  // 2. Body Area (Panes)
  const bodyRows = rows - 3 // Kurangi header (1) + footer (2)

  if (showHelp) {
    buf += renderHelpOverlay(cols, bodyRows)
  } else if (viewMode === 'full') {
    const svc = services[activePane]
    buf += renderBox(svc, cols, bodyRows, true)
  } else if (isHorizontalSplit) {
    const leftWidth = Math.floor((cols - 1) / 2)
    const rightWidth = cols - leftWidth - 1

    const leftBoxLines = getBoxLines(services.backend, leftWidth, bodyRows, activePane === 'backend')
    const rightBoxLines = getBoxLines(services.frontend, rightWidth, bodyRows, activePane === 'frontend')

    for (let r = 0; r < bodyRows; r++) {
      const leftLine = leftBoxLines[r] || ' '.repeat(leftWidth)
      const rightLine = rightBoxLines[r] || ' '.repeat(rightWidth)
      buf += `${leftLine} ${rightLine}\n`
    }
  } else {
    const topHeight = Math.floor(bodyRows / 2)
    const bottomHeight = bodyRows - topHeight

    const topBox = renderBox(services.backend, cols, topHeight, activePane === 'backend')
    const bottomBox = renderBox(services.frontend, cols, bottomHeight, activePane === 'frontend')
    buf += topBox + bottomBox
  }

  // 3. Footer Bar / Hotkeys
  const activeSvc = services[activePane]
  const scrollInfo = activeSvc.autoScroll
    ? `${FG_GREEN}[Auto-Scroll: ON]${RESET}`
    : `${FG_YELLOW}[Scroll Manual: ${activeSvc.scrollOffset} baris]${RESET}`

  const shortcuts = `[Tab/1/2] Ganti Pane | [↑/↓] Scroll | [c] Clear | [r] Restart | [v] Layout | [q] Keluar`
  const footerText = `Fokus: ${activeSvc.color}${BOLD}${activeSvc.name}${RESET} ${scrollInfo}  ${FG_GRAY}${shortcuts}${RESET}`
  const footerTrunc = truncateString(footerText, cols)

  buf += `\x1b[2K${footerTrunc}\n`

  process.stdout.write(buf)
}

function getBoxLines(svc: Service, width: number, height: number, isFocused: boolean): string[] {
  const lines: string[] = []
  const borderCol = isFocused ? `${GS_BURGUNDY}${BOLD}` : FG_GRAY
  const titleCol = isFocused ? `${GS_BURGUNDY}${BOLD}` : BOLD

  const statusBadge = svc.status === 'RUNNING'
    ? `${FG_GREEN}● ONLINE${RESET}`
    : `${FG_YELLOW}● ${svc.status}${RESET}`

  const focusTag = isFocused ? ` ${GS_BURGUNDY_BG}${WHITE_TEXT}${BOLD} AKTIF ${RESET}` : ''
  const titleStr = ` ${titleCol}${svc.name}${RESET} (:http://localhost:${svc.port}) ${statusBadge}${focusTag} `
  const titleLen = stripAnsi(titleStr).length
  const topBarLen = Math.max(0, width - titleLen - 4)

  const topBorder = `${borderCol}┌─${RESET}${titleStr}${borderCol}${'─'.repeat(topBarLen)}┐${RESET}`
  lines.push(truncateString(topBorder, width))

  const innerHeight = Math.max(1, height - 2)
  const innerWidth = Math.max(1, width - 4)

  const totalLogs = svc.logs.length
  let startIndex = 0

  if (svc.autoScroll) {
    startIndex = Math.max(0, totalLogs - innerHeight)
  } else {
    startIndex = Math.max(0, totalLogs - innerHeight - svc.scrollOffset)
  }

  const visibleLogs = svc.logs.slice(startIndex, startIndex + innerHeight)

  for (let i = 0; i < innerHeight; i++) {
    const rawLine = visibleLogs[i] || ''
    const safeLine = truncateString(rawLine, innerWidth)
    const lineLen = stripAnsi(safeLine).length
    const padding = ' '.repeat(Math.max(0, innerWidth - lineLen))
    const row = `${borderCol}│${RESET} ${safeLine}${padding} ${borderCol}│${RESET}`
    lines.push(row)
  }

  const bottomBorder = `${borderCol}└${'─'.repeat(Math.max(0, width - 2))}┘${RESET}`
  lines.push(truncateString(bottomBorder, width))

  return lines
}

function renderBox(svc: Service, width: number, height: number, isFocused: boolean): string {
  const lines = getBoxLines(svc, width, height, isFocused)
  return lines.join('\n') + '\n'
}

function renderHelpOverlay(width: number, height: number): string {
  const lines: string[] = []
  lines.push(`${BOLD}=== BANTUAN TOMBOL PINTAS (HOTKEYS) [GS] GAME STORE ===${RESET}\n`)
  lines.push(`  [Tab]              : Berpindah fokus antara Backend & Frontend`)
  lines.push(`  [1]                : Fokus ke log Backend (Golang Gin + Air)`)
  lines.push(`  [2]                : Fokus ke log Frontend (Nuxt 3 + Bun)`)
  lines.push(`  [↑] atau [k]       : Gulir log ke atas (scroll up)`)
  lines.push(`  [↓] atau [j]       : Gulir log ke bawah (scroll down)`)
  lines.push(`  [PageUp / PageDn]  : Gulir log cepat (15 baris)`)
  lines.push(`  [End / G]          : Loncat ke log terbaru & aktifkan auto-scroll`)
  lines.push(`  [c]                : Bersihkan (clear) log pada pane aktif`)
  lines.push(`  [r]                : Restart service pada pane yang sedang aktif`)
  lines.push(`  [R]                : Restart KEDUA service (Backend & Frontend)`)
  lines.push(`  [v]                : Ganti mode tampilan (Split Horizontal / Split Vertical / Fullscreen)`)
  lines.push(`  [?] atau [h]       : Tutup bantuan ini`)
  lines.push(`  [q] atau [Ctrl+C]  : Keluar dari TUI dan matikan semua server\n`)
  lines.push(`${FG_YELLOW}Tekan sembarang tombol untuk kembali ke tampilan log...${RESET}`)

  while (lines.length < height) {
    lines.push('')
  }
  return lines.slice(0, height).map(l => truncateString(l, width)).join('\n') + '\n'
}

function setupInput() {
  if (process.stdin.isTTY) {
    process.stdin.setRawMode(true)
  }
  process.stdin.resume()
  process.stdin.setEncoding('utf8')

  process.stdin.on('data', (key: string) => {
    if (showHelp) {
      showHelp = false
      scheduleRender()
      return
    }

    // Ctrl+C or 'q' -> Exit
    if (key === '\u0003' || key === 'q' || key === 'Q') {
      cleanupAndExit()
      return
    }

    if (key === '?' || key === 'h') {
      showHelp = true
      scheduleRender()
      return
    }

    const currentSvc = services[activePane]

    // Tab or 1 / 2 -> Toggle / Select Active Pane
    if (key === '\t') {
      activePane = activePane === 'backend' ? 'frontend' : 'backend'
      scheduleRender()
      return
    }
    if (key === '1') {
      activePane = 'backend'
      scheduleRender()
      return
    }
    if (key === '2') {
      activePane = 'frontend'
      scheduleRender()
      return
    }

    // 'v' -> Toggle view mode
    if (key === 'v' || key === 'V') {
      if (viewMode === 'split-h') viewMode = 'split-v'
      else if (viewMode === 'split-v') viewMode = 'full'
      else viewMode = 'split-h'
      scheduleRender()
      return
    }

    // 'c' or 'C' -> Clear logs for active pane
    if (key === 'c' || key === 'C') {
      currentSvc.logs = []
      currentSvc.scrollOffset = 0
      currentSvc.autoScroll = true
      scheduleRender()
      return
    }

    // 'r' -> Restart active service
    if (key === 'r') {
      startService(activePane)
      return
    }

    // 'R' -> Restart both services
    if (key === 'R') {
      startService('backend')
      startService('frontend')
      return
    }

    // Arrow Up / 'k' -> Scroll Up
    if (key === '\x1b[A' || key === 'k') {
      currentSvc.autoScroll = false
      currentSvc.scrollOffset = Math.min(currentSvc.scrollOffset + 3, Math.max(0, currentSvc.logs.length - 5))
      scheduleRender()
      return
    }

    // Arrow Down / 'j' -> Scroll Down
    if (key === '\x1b[B' || key === 'j') {
      currentSvc.scrollOffset = Math.max(0, currentSvc.scrollOffset - 3)
      if (currentSvc.scrollOffset === 0) {
        currentSvc.autoScroll = true
      }
      scheduleRender()
      return
    }

    // Page Up -> Scroll Fast Up
    if (key === '\x1b[5~') {
      currentSvc.autoScroll = false
      currentSvc.scrollOffset = Math.min(currentSvc.scrollOffset + 15, Math.max(0, currentSvc.logs.length - 5))
      scheduleRender()
      return
    }

    // Page Down -> Scroll Fast Down
    if (key === '\x1b[6~') {
      currentSvc.scrollOffset = Math.max(0, currentSvc.scrollOffset - 15)
      if (currentSvc.scrollOffset === 0) {
        currentSvc.autoScroll = true
      }
      scheduleRender()
      return
    }

    // End key -> Jump to bottom & enable autoScroll
    if (key === '\x1b[F' || key === 'G') {
      currentSvc.scrollOffset = 0
      currentSvc.autoScroll = true
      scheduleRender()
      return
    }
  })
}

function init() {
  process.stdout.write(ALT_BUFFER_ON + CURSOR_HIDE + CLEAR_SCREEN)

  setupInput()

  process.stdout.on('resize', () => {
    scheduleRender()
  })

  process.on('SIGINT', cleanupAndExit)
  process.on('SIGTERM', cleanupAndExit)
  process.on('exit', cleanupAndExit)

  // Start both processes
  startService('backend')
  startService('frontend')

  // Health check timer
  setInterval(checkHealth, 2000)
}

init()
