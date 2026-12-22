# work-dashboard

![work-dashboard](docs/screenshot.png)

**[한국어](#한국어) · [English](#english)**

---

## 한국어

Claude Code 사용자를 위한 가벼운 데스크톱 업무 대시보드입니다.
[Munder Difflin](https://github.com/HarnessMD/munder-difflin) 에서 영감을 받아 작게 다시 만들었습니다 —
Electron 앱 대신 OS 의 웹 엔진을 쓰는 작은 앱 하나(Windows 약 13 MB, Wails)입니다. Windows · macOS · Linux 를 지원합니다.

### 다운로드

[Releases](https://github.com/leeyounagh/work-dashboard/releases) 에서 OS 에 맞는 파일을 받으세요.

| OS | 파일 | 처음 열 때 |
|---|---|---|
| Windows 10/11 | `work-dashboard-windows-amd64.exe` | SmartScreen 경고가 뜨면 「추가 정보 → 실행」 |
| macOS (Intel · Apple 칩) | `work-dashboard-macos-universal.zip` | 압축을 풀어 「응용 프로그램」 으로 옮긴 뒤, 서명이 없어서 처음 한 번은 **오른쪽 클릭 → 열기 → 열기**. 그래도 막히면 터미널에서 `xattr -dr com.apple.quarantine /Applications/work-dashboard.app` |
| Linux (x86-64) | `work-dashboard-linux-amd64.tar.gz` | WebKitGTK 가 필요합니다: Ubuntu/Debian `sudo apt install libwebkit2gtk-4.1-0`, Fedora `sudo dnf install webkit2gtk4.1` |

macOS 에서는 단축키가 Ctrl 대신 **Cmd** 입니다 (확대 Cmd +/−/0, 터미널 복사·붙여넣기 Cmd+C/V).
Claude 화면에서 마우스로 드래그해 선택하면 바로 클립보드로 복사되고, 터미널 글자를 직접 고르려면 **Option** 을 누른 채 드래그합니다.

### 무엇을 하나요

- **워크스페이스** — 함께 작업하는 폴더들을 묶습니다. **+ Claude** 는 첫 폴더에서 `claude` 를 열고 나머지는
  `--add-dir` 로 넘기며, 워크스페이스 메모를 `--append-system-prompt-file` 로 전달합니다. **+ 셸** 은 PowerShell 을 엽니다.
- **터미널 + 파일 트리** — 터미널이 앱 안에 있고, Claude 에게 「○○ 코드 열어줘」 라고 하면 그 파일이 트리와 뷰어에 열립니다.
  파일 이름·경로 검색도 됩니다. 앱을 다시 켜면 열려 있던 Claude 대화를 이어서 열 수 있습니다.
- **처음 켜지는 위젯** — 새 워크스페이스는 이 컴퓨터에서 바로 쓸 수 있는 위젯만 켜고 시작합니다.
  폴더가 GitHub 레포이고 `gh` 에 로그인돼 있으면 그 레포의 PR 위젯, git 레포면 워크트리, 그리고 항상 오늘 할 일·Claude 한도·세션 복원.
  Linear · Notion · Teams · QA 처럼 계정이나 설정이 필요한 위젯은 꺼진 채로 「위젯 관리」에 있고,
  설정이 덜 된 위젯은 오류 대신 무엇을 넣으면 되는지 알려 줍니다.
- **켜고 끄는 위젯**
  - PR 리뷰 현황, CI 실패 PR, 리뷰 요청 큐 (GitHub CLI)
  - Linear 내 이슈(할 일 → 진행 중 → 리뷰·확인 중으로 묶음), Linear 알림(나를 부르거나 내가 담당인 것만), Notion 명세 —
    Claude Code 에 이미 연결한 커넥터를 읽기 전용 도구로만 씁니다. 토큰을 따로 발급하지 않아도 됩니다.
    두 Linear 위젯 모두 「팀 키」(예: GRO, CRS)로 워크스페이스마다 자기 도메인만 볼 수 있습니다.
  - **배포 알림 (Teams 채팅)** (여러 개 추가 가능): CI 가 배포 결과 카드를 올리는 Teams 채팅방을 Microsoft 365 커넥터로 읽고,
    `[api]` · `[web]` 같은 서비스 태그로 걸러 워크스페이스마다 자기 서비스 배포만 보여 줍니다.
    카드 제목이 `✅ [서비스] TEST` 처럼 「상태 이모지 · [서비스 태그] · 환경」으로 시작하면 어느 팀의 알림방이든 쓸 수 있습니다.
    채팅방은 Teams 「링크 복사」 주소를 넣고, 내 GitHub 아이디를 넣으면 내 PR 이 표시됩니다.
    한 번 읽은 카드는 저장해 두고 새 카드만 읽습니다 (첫 읽기 약 $0.1, 이어 읽기 약 $0.01).
  - 워크트리 상태, QA 실행, Claude 한도·로그인, 세션 복원
  - **Claude 아티팩트**: 내 아티팩트와 공유받은 아티팩트를 claude.ai 갤러리로 열고, 자주 보는 아티팩트는 「설정」에 이름=링크로 고정합니다
    (헤드리스 Claude 로는 아티팩트 목록을 읽을 수 없어 목록은 갤러리에서 봅니다)
  - 오늘 할 일: 적고 체크, 끝낸 항목은 다음 날 정리
  - 직접 만드는 위젯 (여러 개 추가 가능): **명령 출력**(셸 없이 실행), **링크 모음**, **폴더 문서**(최근 수정 순, 누르면 기본 앱으로 열기)
  - 문서 위젯(폴더 문서·Notion 명세·QA 보고서)에는 검색창이 있습니다
  - 「Claude 에게 추천받기」 에 원하는 것을 적으면 맞는 위젯을 골라 줍니다 (Claude 는 도구 없이 추천만 합니다)
- **도트 사무실** — Claude 세션마다 캐릭터가 하나씩 있고, 훅 이벤트에 따라 책상에서 일하거나 돌아다닙니다.
  진행률과 지금 쓰는 도구가 머리 위에 보이고, 누르면 그 터미널로 갑니다.
  오른쪽 아래 **가이드** 를 누르면 워크스페이스 기술(go.mod, package.json, pubspec.yaml … 을 보고 판단)에 맞는
  기술 블로그를 엽니다. 사이드바의 「가이드 주제」 로 직접 정할 수 있고, 찾지 못하면 AI 관련 사이트를 엽니다.
- **사용량에 따라 바뀌는 사무실**
  - 5시간 한도: 50% 부터 해가 지고, 90% 를 넘으면 책상 스탠드가 켜집니다(야근 모드). 오른쪽 벽 커피포트가 줄어들다
    비면 쉬는 캐릭터들이 「커피…」 하며 줄을 서고, 한도가 초기화되면 아침 햇살이 듭니다.
  - 7일 한도: 60% 부터 화분이 시들고, 85% 를 넘으면 갈색이 되어 잎이 떨어집니다.
  - 세션 토큰: 1만 토큰마다 책상에 서류가 쌓이고(최대 8장), 10만부터 커피잔이 늘고 땀을 흘립니다.
    10만 · 50만 · 100만에서 폭죽과 🏆 가 터지고, 왼쪽 벽 「오늘의 MVP」 액자에 가장 많이 쓴 터미널이 걸립니다.
    MVP 캐릭터는 금색 이름표와 왕관을 늘 달고, MVP 가 바뀌면 왕관이 새 MVP 에게 날아갑니다.
  - 이번 주 누적: 50만이면 책장, 300만이면 소파, 1,000만이면 수족관이 생깁니다.
  - 토큰은 입력 + 캐시 쓰기 + 출력이고 캐시 읽기는 뺍니다(매 턴 대화 전체를 다시 읽는 양이라 너무 커서).
    이어서 연 세션은 대시보드가 연 뒤부터 셉니다.
- **사무실 이벤트**
  - 확인·입력을 1분 넘게 기다리는 캐릭터는 통통 뛰며 「!」 를 띄웁니다.
  - 30분 · 1시간 · 2시간 쉬지 않고 일하면 이름 옆 🔥 가 커집니다 (응답 대기와 잠든 시간은 빼고).
  - 답을 마친 세션에게 가장 가까이 쉬던 캐릭터가 달려와 👏 하이파이브합니다.
  - 배포 알림 (Teams 채팅) 위젯에 새 배포가 오면 벽에 현수막이 뜨고, 내 PR 이 있으면 모두 점프합니다.
  - 하루 업적(오늘 백만 토큰 · 세션 3개 동시 작업 · 1시간 연속 · 하이파이브 5번 · 배포 3번 · 퀴즈 도전)을 달성하면
    현수막과 함께 MVP 액자 아래에 배지가 쌓입니다 (다음 날 새로 시작).
- **쉬는 시간 퀴즈** — 5시간 한도가 50% 미만일 때, 답을 마치고 2분 넘게 쉬는 Claude 세션이 가끔 머리 위 말풍선으로
  「퀴즈 풀래요?」 하고 묻습니다(한 번 물으면 20분 쉼). **예** 를 누르면 그 세션에서 구현한 내용(토큰을 쓴 세션) 또는
  알고리즘 4지선다 1문제를 내 달라는 요청이 터미널에 입력되고, Claude 가 문제를 내고 채점합니다(코드는 고치지 않음).
  터미널에 써 둔 글이 있거나 아직 답한 적 없는 새 탭에는 묻지 않습니다.
- **사무실 꾸미기** — 사무실 오른쪽 위 **🎨 꾸미기** 를 누르면 바닥·벽 테마(어두운 나무 · 밝은 나무 · 체크 타일 · 남색 카펫 · 숲속)를
  고르고, 화분 · 러그 · 얻은 가구(책장 · 소파 · 수족관)를 끌어서 옮길 수 있습니다. 「배치 초기화」 는 위치만 원래대로 돌리고,
  Esc 나 「완료」 로 끝냅니다. 고른 것은 이 컴퓨터에 저장되고, 패널 크기를 바꿔도 비율대로 따라갑니다.
- **화면 확대** — Ctrl + / Ctrl − / Ctrl 0 (배율은 기억됩니다), 패널 폭은 드래그로 조절합니다.

### 구동 원리

브라우저 화면을 품은 데스크톱 프로그램 하나입니다. 화면은 웹 기술(TypeScript)로 그리고, 실제 일은 같은 exe 안의 Go 코드가 합니다.

```
┌─────────────── work-dashboard ─────────────────┐
│ 화면: OS 웹 엔진(WebView2·WebKit) + TS         │
│   ↕ 함수 호출 · 이벤트 (Wails)                 │
│ Go: 터미널(pty) · 파일 · gh/git/claude 실행    │
│     · 127.0.0.1 브리지(Claude 훅 · open_files) │
└────────────────────────────────────────────────┘
   설정 → ~/.work-dashboard/      외부 → gh · claude
```

- **터미널** — Go 가 Windows 가상 콘솔(ConPTY)로 `claude --add-dir … --session-id …` 를 실행하고, 출력은 xterm.js 화면으로 보냅니다.
- **사무실** — Claude 를 띄울 때 훅을 이 PC 의 작은 서버(127.0.0.1, 세션별 토큰)로 보내도록 설정해 두고,
  도구 사용 · 대기 · 완료 신호에 맞춰 캐릭터를 움직입니다. 「코드 열어줘」 는 같은 서버의 `open_files` MCP 도구로 파일 트리에 열립니다.
  토큰 수는 훅이 알려 주는 세션 대화 기록(`~/.claude/projects/…/<session>.jsonl`)을 이어 읽어 셉니다.
  한도 사용률은 「Claude 한도」 위젯과 같은 값을 2분마다 받아 씁니다.
- **위젯** — 화면이 3분마다 Go 에 데이터를 요청하면, Go 가 `gh`(PR) · `git`(워크트리) · 파일(문서) ·
  `claude -p`(리니어 · 노션, 기본 도구 없이 읽기 전용 커넥터 도구만)로 가져옵니다.
- **저장 · 통신** — 설정은 각자 PC 의 JSON 파일이고 서버 · 계정 · 토큰 저장이 없습니다. 바깥 통신은 사용자가 로그인해 둔 `gh` 와 `claude` 를 빌려 쓰는 것뿐입니다.

### 필요한 것

- Windows 10/11 (WebView2 런타임은 Windows 11 에 기본 포함), macOS 11 이상, 또는 WebKitGTK 4.1 이 있는 Linux
- 데이터 위젯용 [Claude Code](https://claude.com/claude-code) 와 [GitHub CLI](https://cli.github.com/)

### 내 데이터

이 레포에는 개인 정보가 없습니다. 워크스페이스와 설정은 사용자별로 `~/.work-dashboard/` 에 저장됩니다
(`workspaces/<id>.json`, `notes/<id>.md`, 사무실용 날짜별 토큰 사용량 `tokens.json` — 최근 14일).
로그인 토큰 · API 키는 저장하지 않습니다.
`settings.json` 은 내 PC 에만 두는 선택 설정입니다. 예를 들어 `{"claudePermissionMode": "bypassPermissions"}` 로 두면
대시보드에서 여는 Claude 세션이 모두 `--permission-mode bypassPermissions` 로 시작합니다
(`acceptEdits` · `auto` · `bypassPermissions` · `dontAsk` · `manual` · `plan`). 파일이 없으면 Claude 기본 모드입니다.
`"claudeModel": "claude-opus-5-6"` 을 함께 넣으면 대시보드 세션만 `--model claude-opus-5-6` 으로 시작합니다
(`opus` · `sonnet` 같은 별칭도 됩니다). 비워 두면 Claude Code 의 기본 모델입니다.
`WD_DATA_DIR=<절대 경로>` 로 다른 데이터 폴더를 쓸 수 있습니다 (데모·스크린샷용).

### 내 캐릭터 쓰기

사무실은 CC0 Ninja Adventure 캐릭터를 씁니다. 쓸 권리가 있는 다른 그림을 쓰려면
`~/.work-dashboard/characters/*.png` 에 스프라이트 시트를 넣으세요 (아래/위/왼쪽/오른쪽 4열 × 7행의 정사각 프레임,
0–3행 걷기, 4행 책상 작업 동작, 5–6행 쉴 때 랜덤으로 나오는 포즈 8개 — 16×16 이면 64×112, 프레임 크기는 자유, 파일당 512 KB 이하).
파일은 내 컴퓨터에만 있고, 새 세션마다 다른 세션이 쓰지 않는 캐릭터가 랜덤으로 나옵니다. `guide.png` 는 사무실 가이드가 됩니다.

### 사무실 펫 · 판넬

- **펫:** `~/.work-dashboard/pets/<이름>.png` 에 [Petdex](https://petdex.dev) 형식 시트(8열 × 9행: 가만히, 오른쪽·왼쪽 달리기, 손 흔들기, 점프, 실망, 기다리기 …,
  최대 4마리, 파일당 1 MB · 한 변 4096px 이하. 프레임이 112px 이하면 그 크기 그대로 선명하게, 더 크면 80px로 줄여 그립니다)를 넣으면 일하지 않는 펫이 사무실을 돌아다닙니다. 아무도 일하지 않으면 (소파가 있으면 소파에서) 늘어지고,
  연속 작업 🔥 중인 캐릭터를 구경하고, 입력을 오래 기다리는 「!」 캐릭터를 찌르러 가고, 판넬을 구경합니다. 클릭하면 손을 흔들며
  `<이름>.txt` 의 대사(한 줄에 하나, 최대 30줄 · 줄당 40자) 중 하나를 말합니다.
  펫이 여러 마리면 파일 이름 순으로 첫 번째가 대장이 되고, 나머지는 가끔 대장을 따라다니다가 대장이 늘어지면 옆에 같이 웅크립니다 (예: `1-gintoki.png`, `2-gintoki-cat.png`).
- **판넬:** `~/.work-dashboard/decor/*.png` 의 그림(최대 8장, 파일당 512 KB 이하)이 바닥에 판넬로 섭니다. 「🎨 꾸미기」에서 가구처럼 끌어 옮길 수 있습니다.
- 둘 다 내 컴퓨터에만 있는 파일이라, 다시 배포할 수 없는 팬아트도 개인적으로 쓸 수 있습니다.

### 개발

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
WD_DEV_UNLOCK=1 wails dev               # 라이브 리로드 (없으면 로컬 데이터가 잠깁니다, 아래 참고)
wails build -ldflags "-s -w"           # build/bin/work-dashboard.exe (macOS: -platform darwin/universal, Linux: -tags webkit2_41)

go test -cover ./...
cd frontend && npm test
```

> **`wails dev` 보안 주의:** Wails 개발 서버는 어느 출처의 웹소켓 호출이든 받기 때문에, 브라우저에 열린 아무 웹 페이지나
> 바인딩된 메서드를 부를 수 있습니다. 그래서 개발 빌드에서는 명령을 실행하거나 로컬 데이터를 돌려주는 메서드가 모두 막혀 있고,
> `WD_DEV_UNLOCK=1` 일 때만 풀립니다. 그동안은 믿을 수 없는 사이트를 열지 마세요. 배포 빌드는 해당 없습니다.

---

## English

A lightweight desktop work dashboard for Claude Code users.
Inspired by [Munder Difflin](https://github.com/HarnessMD/munder-difflin), rebuilt small:
one small app using the operating system's web engine (~13 MB on Windows, Wails) instead of an Electron app. It runs on
Windows, macOS and Linux.

### Download

Get the file for your OS from [Releases](https://github.com/leeyounagh/work-dashboard/releases).

| OS | File | First start |
|---|---|---|
| Windows 10/11 | `work-dashboard-windows-amd64.exe` | if SmartScreen warns, "More info → Run anyway" |
| macOS (Intel and Apple silicon) | `work-dashboard-macos-universal.zip` | unzip, move it to Applications; it is not signed, so the first time **right-click → Open → Open**. Still blocked: `xattr -dr com.apple.quarantine /Applications/work-dashboard.app` |
| Linux (x86-64) | `work-dashboard-linux-amd64.tar.gz` | needs WebKitGTK: Ubuntu/Debian `sudo apt install libwebkit2gtk-4.1-0`, Fedora `sudo dnf install webkit2gtk4.1` |

On macOS the shortcuts use **Cmd** instead of Ctrl (zoom Cmd +/−/0, terminal copy/paste Cmd+C/V).
A mouse selection in Claude is copied straight to the clipboard; hold **Option** while dragging to select terminal text yourself.

### What it does

- **Workspaces** — group the folders you work on together. **+ Claude** starts `claude` in the first folder with
  `--add-dir` for the others and the workspace notes via `--append-system-prompt-file`; **+ 셸** opens PowerShell.
- **Terminals + file tree** — embedded terminals; files Claude opens for you ("open the X code") appear in the tree and
  viewer. File name/path search, and Claude conversations that were open can be resumed after a restart.
- **What starts switched on** — a new workspace turns on only the widgets that work on this computer: PR widgets
  for the folder's GitHub repositories when `gh` is logged in, worktrees for git folders, and always to-dos, Claude usage and
  session restore. Linear, Notion, Teams and QA need an account or settings, so they wait in widget management;
  a widget that isn't set up yet says what to fill in instead of showing an error.
- **Toggleable widgets**
  - PR reviews, CI failures, review queue (GitHub CLI)
  - My Linear issues (grouped: to do → in progress → in review/test), Linear inbox (only mentions, assignments and my
    own issues), Notion specs — through the connectors you already set up in Claude Code, with read-only tools only.
    No extra API tokens. Both Linear widgets take team keys (e.g. GRO, CRS), so each workspace sees its own domain.
  - **Teams deploy notifications** (can be added several times): reads the deploy cards of a Teams chat through the
    Microsoft 365 connector and filters them by service tag (`[groupware]`, `[cruise]`, …), so each workspace shows
    only its own deploys. Paste the chat's "Copy link" address; add your GitHub login to mark your PRs. Cards are kept
    once read, so later refreshes only read new ones (about $0.1 the first time, about $0.01 after).
  - Worktrees, QA runs, Claude usage limits & login, session restore
  - **Claude artifacts**: opens the claude.ai gallery of your artifacts and the ones shared with you; pin the ones you open often
    as name=link in its settings (headless Claude cannot list artifacts, so the list itself is in the gallery)
  - Today's to-dos: write, tick, finished items are cleared the next day
  - Your own widgets, as many as you like: **command output** (no shell), **links**, **folder documents** (newest first,
    opens with the default app)
  - Document widgets (folder documents, Notion specs, QA reports) have a search box
  - Describe what you want and Claude suggests widgets (Claude gets no tools, it only suggests)
- **Pixel office** — each Claude session is a character that works at a desk or wanders, driven by Claude hooks, with
  progress and the current tool above its head; click it to jump to its terminal. Click the **guide** (bottom right)
  for a tech blog matching the workspace (detected from go.mod, package.json, pubspec.yaml, …, or set by the workspace's
  guide topics), or an AI site when nothing matches.
- **An office that follows your usage**
  - 5-hour limit: dusk from 50%, desk lamps from 90% (working late). The coffee pot on the right wall drains, and when
    it is empty idle characters queue at it ("커피…"); a limit reset brings the morning sun.
  - 7-day limit: the plants wilt from 60% and turn brown, dropping leaves, from 85%.
  - Session tokens: paper piles up on the desk every 10K tokens (up to 8 sheets); from 100K coffee cups appear and the
    character sweats. 100K, 500K and 1M set off confetti and a 🏆, and the "오늘의 MVP" frame on the left wall shows
    the terminal that used the most. The MVP wears a crown and a gold name tag; when the MVP changes, the crown flies over.
  - This week's total: a bookshelf at 500K, a sofa at 3M, an aquarium at 10M.
  - Tokens are input + cache writes + output; cache reads are left out (every turn re-reads the whole conversation,
    which would dwarf the rest). A resumed session counts from when the dashboard opened it.
- **Office events**
  - A character waiting on you for over a minute hops and shows a "!".
  - 30 minutes, 1 hour and 2 hours of work without a break grow a 🔥 by the name (waits and sleep don't count).
  - When a session finishes, the nearest idle character runs over for a 👏 high five.
  - A new deploy in the Teams deploy widget puts a banner on the wall; everyone jumps when it includes your PR.
  - Daily achievements (1M tokens today, 3 sessions at once, 1 hour streak, 5 high fives, 3 deploys, a quiz) show a
    banner and leave a badge under the MVP frame (reset each day).
- **Quiz breaks** — while the 5-hour limit is under 50%, a Claude session that finished and has been idle for over two
  minutes sometimes asks "퀴즈 풀래요?" in a speech bubble (at most once every 20 minutes). **예** types a request into
  its terminal for one multiple-choice question about what the session built (if it used tokens) or an algorithm
  question; Claude asks and grades it without touching the code. Sessions with text typed in, or new tabs that have
  not answered yet, are never asked.
- **Decorate the office** — **🎨 꾸미기** at the office's top right picks a floor/wall theme (dark wood, light wood,
  checker tiles, navy carpet, forest) and lets you drag the plants, the rug and the earned furniture (bookshelf, sofa, aquarium).
  「배치 초기화」 puts the furniture back; Esc or 「완료」 finishes. Saved on this computer, and kept in proportion when the panel is resized.
- **Zoom** — Ctrl + / Ctrl − / Ctrl 0 (remembered); drag the panel edges to resize.

### How it works

One desktop program with a browser view inside: the UI is web tech (TypeScript), the real work is done by Go code in
the same executable.

```
┌─────────────── work-dashboard ─────────────────┐
│ UI: OS web engine (WebView2 / WebKit) + TS     │
│   ↕ calls · events (Wails)                     │
│ Go: pty terminals · files · gh/git/claude      │
│     · 127.0.0.1 bridge (hooks, open_files)     │
└────────────────────────────────────────────────┘
   settings → ~/.work-dashboard/   outside → gh · claude
```

- **Terminals** — Go runs `claude --add-dir … --session-id …` in a Windows pseudo console (ConPTY) and streams it to xterm.js.
- **Office** — Claude is started with hooks that post to a small local server (127.0.0.1, per-session tokens); tool
  use, waiting and done move the characters. "Open that code" goes through the same server's `open_files` MCP tool.
  Token counts come from reading on through the session transcript the hooks point to
  (`~/.claude/projects/…/<session>.jsonl`); the limit percentages are the Claude usage widget's, fetched every 2 minutes.
- **Widgets** — every 3 minutes the UI asks Go, which reads `gh` (PRs), `git` (worktrees), files (documents) or
  `claude -p` (Linear, Notion — no built-in tools, read-only connector tools only).
- **Storage & network** — settings are JSON files on your own PC; no server, account or stored tokens. The only outside
  traffic is the `gh` and `claude` you are already logged into.

### Requirements

- Windows 10/11 (the WebView2 runtime ships with Windows 11), macOS 11+, or Linux with WebKitGTK 4.1
- [Claude Code](https://claude.com/claude-code) and the [GitHub CLI](https://cli.github.com/) for the data widgets

### Local data

Nothing personal lives in this repository. Workspaces and settings are stored per user in `~/.work-dashboard/`
(`workspaces/<id>.json`, `notes/<id>.md`, and `tokens.json` — daily token usage for the office, last 14 days).
Login tokens and API keys are never written there.
`settings.json` holds optional preferences that stay on your machine: `{"claudePermissionMode": "bypassPermissions"}`
starts every Claude session the dashboard opens with `--permission-mode bypassPermissions` (`acceptEdits`, `auto`,
`bypassPermissions`, `dontAsk`, `manual` or `plan`). Without the file Claude uses its default mode.
Add `"claudeModel": "claude-opus-5-6"` to start only the dashboard's sessions with `--model claude-opus-5-6`
(aliases such as `opus` or `sonnet` work too). Leave it out to use Claude Code's default model.
Set `WD_DATA_DIR=<absolute path>` to use another data folder (demos, screenshots).

### Your own characters

The office uses the CC0 Ninja Adventure characters. To use other art you are allowed to use, put sprite sheets in
`~/.work-dashboard/characters/*.png` (4 columns down/up/left/right × 7 rows of square frames, rows 0–3 walking,
row 4 working at a desk, rows 5–6 up to 8 idle poses shown at random — 64×112 for 16×16 frames, any frame size works, up to 512 KB each). They stay on your
computer; each new Claude session gets a random one no other session is using, and `guide.png` becomes the office guide.

### Office pets and standees

- **Pets:** put a [Petdex](https://petdex.dev)-style sheet (8 columns × 9 rows: idle, run right, run left, wave, jump, sad, wait, …; up to 4 pets,
  1 MB and 4096 px a side each; frames up to 112 px tall are drawn as they are, crisp, and bigger ones are shrunk to 80 px) in `~/.work-dashboard/pets/<name>.png` and it ambles about the office doing no work. It lounges (on the sofa, if there is one)
  when nobody is working, watches whoever is on a 🔥 work streak, pokes a character left waiting on you, and looks at the standees. Click it and it waves
  and says one of the lines in `<name>.txt` (one per line, up to 30 lines of 40 characters).
  With several pets, the first by file name leads; the others now and then follow it and curl up beside it when it lounges (e.g. `1-gintoki.png`, `2-gintoki-cat.png`).
- **Standees:** pictures in `~/.work-dashboard/decor/*.png` (up to 8, 512 KB each) stand on the floor; drag them in 「🎨 꾸미기」 like the furniture.
- Both stay on your computer, so fan art you may not redistribute is fine for your own use.

### Develop

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
WD_DEV_UNLOCK=1 wails dev               # live reload (local data is locked without it, see below)
wails build -ldflags "-s -w"           # build/bin/work-dashboard.exe (macOS: -platform darwin/universal, Linux: -tags webkit2_41)

go test -cover ./...
cd frontend && npm test
```

> **Security note for `wails dev`:** the Wails dev server accepts websocket calls from any origin, so any web page open
> in a browser could call the bound methods. Every method that runs commands or returns local data is therefore
> disabled in dev builds unless you start with `WD_DEV_UNLOCK=1`; don't browse untrusted sites while doing so.
> Release builds are not affected.

### Layout

```
main.go, app.go           Wails entry point and the methods bound to the UI
terminals.go, agents.go   terminals, Claude sessions, hook events
officetokens.go           session token counts for the office
widgets.go, localwidgets.go, folderwidget.go, linearfilter.go, teamswidget.go, recommend.go, guide.go
                          widget data, recommendations, office guide
mcpservers.go             MCP servers a connector lookup hides (keeps its context small)
internal/widget           widget catalog + setting validation
internal/workspace        workspace model + JSON store
internal/term             pseudo-terminal sessions (ConPTY via go-pty)
internal/launch           workspace → claude / shell command lines, settings.json
internal/bridge           localhost bridge for Claude hooks and the open_files MCP tool
internal/claudeask        headless `claude -p` lookups through connectors
internal/teamsdeploy      Teams deploy cards: parse, store, filter by service
internal/command          no-shell command runner for the command widget
internal/files            file tree, viewer, search (kept inside the workspace)
internal/tokens           transcript token reader + daily totals (tokens.json)
frontend/                 Vite + TypeScript UI (dark-gray tokens in src/styles/tokens.css)
```

## License

MIT · Characters: [Ninja Adventure](https://pixel-boy.itch.io/ninja-adventure-asset-pack) (CC0), see
`frontend/src/assets/characters/LICENSE.md`.
