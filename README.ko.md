<div align="center">

# Antigravity Server

내 안티그래비티로 들어가는 두 번째 현관.  
모바일 웹 UI를 고치고, UI는 구글 중계를 거치지 않고, 값싼 리눅스 서버에서 알아서 돌아갑니다.

[![release](https://img.shields.io/github/v/release/AFSlayer/antigravity-server?style=flat-square&color=4f7cff)](https://github.com/AFSlayer/antigravity-server/releases/latest)
[![ci](https://img.shields.io/github/actions/workflow/status/AFSlayer/antigravity-server/ci.yml?branch=main&style=flat-square)](https://github.com/AFSlayer/antigravity-server/actions/workflows/ci.yml)
[![license](https://img.shields.io/badge/license-Apache--2.0-blue?style=flat-square)](LICENSE)

| 공식 원격 | 같은 서버, `agy-server` 경유 |
| :---: | :---: |
| <img src="docs/assets/compare-official.png" width="380" alt="공식 원격 브릿지로 접속한 폰의 대화 목록" /> | <img src="docs/assets/compare-agy.png" width="380" alt="같은 대화 목록을 agy-server로 접속 — 프로젝트마다 새 대화 버튼, 행마다 케밥 메뉴" /> |
| 프로젝트에 `+` 없음. 대화에 `⋮` 없음. | 프로젝트별 새 대화, 행마다 삭제 / 이름 변경 / 고정 / 보관. |

<sub>헤드리스 리눅스 서버 한 대, 현관 두 개. 몇 분 간격으로 촬영.</sub>

[English](README.md) · [中文](README.zh-CN.md) · [日本語](README.ja.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

</div>

---

## 왜 Antigravity Server인가? (공식 원격 브릿지 비교)

구글이 `antigravity.google.com`에 공식 원격 브릿지를 내놨습니다. 같은 계정으로 로그인하면 안티그래비티가 켜져 있고 원격 접속이 허용된 내 모든 머신에 닿습니다. **이제 "폰에서 내 에이전트를 쓴다"는 것 자체는 이 프로젝트가 제공할 일이 아니고**, 헤드리스 리눅스 서버도 그 목록에 잡힙니다.

공식 브릿지가 폰으로 내려주는 것은 데스크톱 웹 번들 그대로입니다. `agy-server`의 존재 이유가 여기입니다 — 같은 안티그래비티 코어 앞에 **두 번째 직접 현관**으로 서서, 나가는 번들을 터치로 쓸 수 있게 고쳐 씁니다.

둘은 배타적이지 않습니다. `agy-server`가 켜는 것도 공식 브릿지가 쓰는 `remoteControlEnabled` 설정 하나이므로, 한 머신이 양쪽을 동시에 서빙합니다 — 편한 주소를 쓰면 됩니다.

| | 공식 원격 (`antigravity.google.com`) | Antigravity Server (`agy-server`) |
| :--- | :--- | :--- |
| **모바일 웹 UI** | 데스크톱 번들 그대로 | 터치용 **런타임 패치 100개 이상** |
| **대화 관리** | 모바일에서 삭제·고정·보관 불가 | 케밥 메뉴와 타이틀바에서 **삭제, 이름 변경, 고정, 보관** |
| **프로젝트 이동** | 프로젝트 `(+)` 버튼 없음; 하단 입력창으로 전환 | 프로젝트 목록 헤더에 **`(+)` 버튼 복원** |
| **메시지 액션** | 되돌리기·복사가 호버 뒤에 숨음 | 터치에서 **되돌리기(`↶`)·복사(`📋`) 상시 노출** |
| **iOS 키보드 및 한글 입력** | 하단 Safe Area 여백 잔류, 포커스 시 뷰포트 출렁임, 엔터 시 한글 조합 깨짐("안녕녀" 등) | 상단 내비바 고정, Safe Area 축소, 적응형 듀얼 모드 질문 모달 인터랙션 및 모바일 한글/CJK IME 조합 보호(엔터·백스페이스 시 글자 꼬임 방지) |
| **파일 업로드** | 1MB RPC 텍스트 용량 제한 | 대용량 로그·HAR·데이터셋용 **청크 스트리밍 업로더** |
| **연결 경로** | 구글 서버 중계 | **직접 연결** — 내 도메인, 로컬 네트워크, VPN |
| **서버 재기동 / 연결 단절** | 서버 재시작 시 CSRF 토큰 변경으로 연결 영구 단절, 수동 새로고침 필수 | **새로고침 없는 자동 재연결** — CSRF 토큰 영속화 및 gRPC status 14 변환으로 서버 재시작 시 자동 복구 |
| **메모리 유지보수** | 장기 구동 시 메모리가 수 GB 이상 지속 누적 | **일일 유휴 재시작** — 작업 중단 없이 유휴 시간대에 언어 서버를 자동 재기동하여 메모리를 약 450MB 수준으로 리셋 |
| **구글 계정 없이 접근** | 불가 — 계정이 곧 관문 | 내 비밀번호(PBKDF2), 세션, 레이트 리밋 |

---

## 빠른 시작

### 옵션 1: 리눅스 서버 / 클라우드 VPS (권장)

헤드리스 리눅스 인스턴스(오라클 클라우드 프리티어, AWS, DigitalOcean, 홈 서버 등)에서 실행:

```bash
curl -fsSL https://raw.githubusercontent.com/AFSlayer/antigravity-server/main/scripts/install.sh | bash
```

설치 스크립트 동작 과정:
1. 사용할 도메인(예: `agy.example.com`)과 워크스페이스 경로를 입력받습니다.
2. 구글 공식 빌드 버킷(`storage.googleapis.com`)에서 `language_server` 바이너리를 직접 다운로드합니다. (구글 바이너리를 재배포하지 않습니다.)
3. Caddy 자동 HTTPS 설정, systemd 서비스 등록, 접속 비밀번호 설정을 완료합니다.

#### Google 계정 인증
서버 최초 접속 시:
- **웹 UI에서 직접 로그인**: 브라우저에서 서버 접속 후 **설정(Settings)** 메뉴에서 Google 로그인을 바로 진행합니다.
- **기존 토큰 복사 (선택 사항)**: 이미 로컬 데스크톱에서 로그인한 적이 있다면 토큰을 복사하여 즉시 인증할 수도 있습니다:
  ```bash
  scp ~/.gemini/jetski-standalone-oauth-token user@your-server:~/.gemini/
  ```

---

### 데스크톱 컴패니언: 더 이상 동작하지 않음

> [!WARNING]
> **데스크톱 컴패니언은 더 이상 동작하지 않습니다.** 2.34.0부터 Antigravity 데스크톱 앱이 언어 서버의 접근 토큰을 다른 프로그램에 내주지 않고, 앱은 스스로 업데이트되기 때문에 `agy-server`가 연결할 수 없어 웹 UI가 빈 화면으로 남습니다. 자세한 내용은 [#98](https://github.com/AFSlayer/antigravity-server/issues/98)을 참고하세요.
>
> 데스크톱의 Antigravity를 스마트폰에서 쓰려면 Google 공식 원격 기능 `antigravity.google.com`을 사용하세요. 모바일 패치가 필요하면 옵션 1처럼 서버에서 `agy-server`를 실행하세요.

---

## 모바일 PWA 설정 (홈 화면에 추가)

Antigravity Server는 PWA(Progressive Web App) 규격을 완벽 지원합니다. 모바일 브라우저에서 '홈 화면에 추가'하면 **주소창과 하단 툴바가 없는 전체화면 독립형(Standalone) 앱**으로 실행됩니다:

- **iOS (Safari)**: 하단 **공유 버튼(`⎋`)** 탭 → **'홈 화면에 추가(Add to Home Screen)'** 선택
- **Android (Chrome)**: 우측 상단 **메뉴(`⋮`)** 탭 → **'앱 설치'** 또는 **'홈 화면에 추가'** 선택

Android에서는 서버를 HTTPS로 열 때만 Chrome이 앱으로 설치합니다. v0.2.81 이전에 추가한 바로가기는 주소 표시줄이 남은 채 열리니, 지우고 다시 설치하세요.

> [!TIP]
> 홈 화면 아이콘으로 실행하면 가상 키보드가 올라올 때 브라우저 툴바가 흔들리지 않고 **0px 키보드 밀착 패치**가 완벽하게 동작합니다.

---

## 주요 기능

### ⚡ 모바일 맞춤형 UX 패치
- **터치 액션 버튼**: 내 메시지 말풍선에 되돌리기(`↶`) 및 복사(`📋`) 버튼 상시 노출.
- **완전한 대화 제어**: 상단바 메뉴를 통한 대화 삭제 및 목록 메뉴를 통한 고정(Pin) / 보관(Archive).
- **정밀 가상 키보드 트래킹**: 온스크린 키보드가 올라올 때 상단 내비바를 고정한 채 Safe Area 여백을 0px로 축소하여 대화창이 키보드 상단에 완벽 안착.
- **스크롤 앵커링 및 상단 가드**: 긴 대화창에서 이전 대화를 보기 위해 상단으로 스크롤할 때 연쇄적인 무한 데이터 호출(fetch storm)을 방지하고 스크롤 위치를 안정적으로 고정.

<div align="center">
<img src="docs/assets/demo.gif" width="320" alt="폰 브라우저에서 동작하는 패치된 모바일 웹 UI" />
</div>

---

### 📁 대용량 파일 청크 스트리밍 업로드
공식 Antigravity는 1MB RPC 용량 제한으로 대용량 파일을 첨부할 수 없습니다. `agy-server`는 청크 스트리밍 업로더를 주입하여 대용량 로그나 데이터셋도 워크스페이스로 직접 전송합니다:

<div align="center">
<img src="docs/assets/upload.gif" width="560" alt="대용량 파일 청크 스트리밍 업로더 데모" />
</div>

---

### 🖥️ 데스크톱 웹 브라우저 접속 화면
스마트폰뿐만 아니라 노트북이나 PC의 일반 데스크톱 웹 브라우저에서도 최적화된 화면으로 접속할 수 있습니다:

<div align="center">
<img src="docs/assets/desktop.png" width="700" alt="데스크톱 브라우저에서 실행 중인 Antigravity Web UI" />
</div>

---

### 🔄 무중단 자동 업데이트 및 일일 메모리 유지보수
헤드리스 리눅스 서버에서 `agy-server`는 내장된 백그라운드 자동 업데이트 서비스를 제공합니다:
- 매일 구글 공식 릴리즈 버킷을 확인하여 새로운 `language_server` 버전을 감지합니다.
- 코어 바이너리를 무중단 원자적(Atomic) 방식으로 안전하게 교체합니다.
- **일일 유휴 재시작 (Daily Idle Restart)**: 최신 버전 상태일 때, 활성 스트림이 0개이고 15분 이상 요청이 없는 유휴(Idle) 시간대에 `language_server`를 안전하게 1회 재기동하여 장시간 누적된 대화 기록 및 언어 서비스 메모리를 자동으로 리셋합니다. 작업 중이거나 활성 트래픽이 감지되면 재시작을 10분씩 지연(defer)하여 작업을 방해하지 않습니다.
- 수동 업데이트 확인 및 실행: `agy-server update`

---

### 🔁 새로고침 없는 자동 재연결 및 세션 유지
언어 서버가 재시작되거나(업데이트 또는 서비스 재시작) 일시적인 네트워크 끊김이 발생할 때:
- **CSRF 토큰 영속화**: 서버 재시작 후에도 동일한 인증 토큰을 유지하여 세션 불일치 차단을 원천 방지합니다.
- **gRPC-Web 프로토콜 변환**: 일시적인 업스트림 끊김 시 502 HTML 대신 표준 `grpc-status: 14` (Unavailable)를 반환하여, 안티그래비티 번들 내장 상태 구독 스트림이 브라우저 새로고침 없이 수 초 내에 자동으로 다시 연결됩니다.
- **재연결 후 끊김 경고 배너 자동 해제**: 서버 재연결이 성공하여 통신이 정상화되면 컴포저 하단에 남아있는 'Lost connection' 경고 배너를 즉시 감지하여 자동으로 닫습니다.
- **로딩 스피너 스턱(Stuck) 자동 탈출 가드**: 모바일 WebKit의 HTTP/2 다중화 스트림 지연으로 fetch와 WebSocket 트래픽이 모두 끊긴 채 스피너가 30초 이상 지속될 경우 클라이언트 워치독이 즉시 연결을 갱신하여 무한 로딩을 방지합니다.
- **WebSocket RPC 전송**: 대화 및 Cascade RPC를 fetch 스트리밍 대신 번들에 내장된 `/connect-websocket` 연결로 전송합니다. iOS Safari는 fetch 스트림 응답을 중간에 자주 멈추는데, 이 때문에 대화 목록이 비어 있거나 대화 스피너가 끝없이 돌던 문제를 막습니다. 자동으로 fetch로 돌아가지는 않습니다. 모든 클라이언트에서 끄려면 서버를 `--disable-patch websocket-transport-default`로 실행하거나 `AGY_DISABLE_PATCHES=websocket-transport-default`를 설정합니다. 한 번만 fetch로 열려면 `?useWebSocket=false`를 붙입니다.
- **빠른 WebSocket 연결**: `agy-server`가 `/connect-websocket` 연결을 직접 종료하고 브라우저로 보내는 데이터를 압축합니다. 언어 서버는 처음 대화 목록을 압축 없는 JSON으로 보내는데, 같은 데이터를 fetch로 받을 때보다 몇 배 큽니다. 번들이 로딩되는 동안 문서 헤드에서 이 연결을 미리 열고, 번들의 생존 확인도 ping 응답을 2초가 아니라 30초까지 기다립니다. 느린 모바일 회선에서 전송 도중 연결이 끊겨 처음부터 다시 받던 문제를 막습니다. 패치된 번들은 서버 시작 때 백그라운드에서 미리 준비해 두어 첫 접속이 그것을 기다리지 않습니다. 업그레이드를 그대로 전달하던 방식으로 되돌리려면 서버를 `AGY_WS_RELAY=off`(`0`, `false`, `no` 지원)로 시작하거나 `--no-ws-relay` 플래그를 전달합니다. (조기 연결과 liveness probe 완화는 유지되며, WebSocket 전송 자체를 끄려면 `--disable-patch websocket-transport-default`를 사용합니다.)

---

### 📝 웹 UI 내 룰 & 스킬 편집기
서버 터미널에 직접 접속하지 않고도 웹 브라우저에서 에이전트 지침(`~/.gemini/GEMINI.md`, `~/.gemini/config/skills/`)과 프로젝트 룰을 수정할 수 있습니다:
- **Settings → Customizations** 메뉴로 이동합니다.
- 룰 또는 스킬 항목 우측의 **Edit** 버튼을 클릭하여 인라인 에디터를 엽니다.
- 내용 수정 후 **Save**를 클릭하면 호스트 파일시스템에 원자적으로 저장되어 즉시 반영됩니다.

---

### 🧩 커스텀 플러그인
직접 만든 JavaScript나 CSS를 웹 UI에 불러올 수 있습니다. 테마나 글꼴, 작은 화면 수정에 쓸 수 있고, 브라우저 확장이 돌지 않는 아이폰 홈 화면 앱에서도 적용됩니다:
- **Settings → Appearance → Custom Plugins**에서 **Choose file**을 눌러 서버에 있는 `.js` 또는 `.css` 파일을 고릅니다. 경로를 직접 입력해도 됩니다.
- 플러그인은 그 파일과 연결됩니다. 파일을 고치고 새로고침하면 바로 반영되고, 파일이 사라지면 `~/.agy-remote/custom-plugins/`에 보관한 사본을 씁니다.
- 에이전트가 고칠 수 있는 파일은 연결하지 않고 복사합니다. agy-server의 작업공간 폴더와, 에이전트가 메모와 임시 파일을 두는 `~/.gemini`, `~/.agents`, `~/.agent` 안의 파일이 여기에 해당합니다. 작업공간 폴더는 `--workspace-root`로 정하며 기본값은 `~/antigravity/workspace`입니다. 고친 내용을 반영하려면 다시 추가합니다. 대화에서만 연 폴더처럼 에이전트가 작업하는 다른 폴더는 여기에 해당하지 않으니, 그런 곳에는 플러그인을 두지 마세요.
- 스크립트 플러그인은 앱이 화면을 그리기 전에 실행될 수 있으니, 바꿀 요소가 나타날 때까지 기다리게 만드세요.
- 플러그인은 서버에 로그인한 모든 기기에 함께 적용됩니다. 같은 화면에서 끄거나 지울 수 있고, 변경은 새로고침하면 적용됩니다.
- 플러그인 때문에 화면이 깨지면 주소에 `?agy-safe=1`을 붙여 열면 플러그인 없이 열리고, 그 상태에서 끌 수 있습니다. 아이폰 홈 화면 앱에는 주소창이 없으니 Safari에서 `?agy-safe=1`을 붙인 주소로 열어 끄면 앱에도 다음 새로고침 때 반영됩니다. 웹 UI 없이 끄려면 서버를 `--disable-patch custom-plugins-loader`로 실행하거나, `~/.agy-remote/custom-plugins/state.json`의 `enabled`에서 플러그인 이름을 지웁니다.

> [!CAUTION]
> 플러그인은 서버에 로그인한 모든 브라우저에서 웹 UI와 같은 권한으로 실행되며, 에이전트와 터미널까지 다룰 수 있습니다. 믿을 수 있는 파일만 추가하세요.

> [!NOTE]
> Antigravity의 에이전트 플러그인이나 Customizations의 UI Plugins와는 다른 기능입니다. agy-powertools처럼 데스크톱 앱용으로 만든 확장은 지원하지 않습니다. 계정 전환, 사용량 대시보드, 프록시처럼 데스크톱 앱의 보조 프로세스나 Chrome 디버깅이 필요한 기능은 `agy-server`에서 동작하지 않습니다.

---

## 프로덕션 리버스 프록시 연동 (Caddy / Nginx)

에이전트의 실시간 스트리밍 응답(SSE) 및 WebSocket 통신, 대용량 파일 업로드를 위해 프록시의 **버퍼링 비활성화**와 **WebSocket 업그레이드** 설정이 필요합니다. 웹 UI의 주요 대화 RPC가 `/connect-websocket`을 통해 통신하므로 프록시에서 WebSocket 업그레이드를 통과시켜야 합니다. `agy-server`는 `Origin`이 전달된 `Host`나 `X-Forwarded-Host`와 다른 WebSocket 핸드셰이크를 거부하므로 이 헤더를 그대로 넘겨야 합니다. 업그레이드를 켤 수 없는 환경이라면 서버를 `--disable-patch websocket-transport-default`로 실행합니다:

### Caddy
```caddyfile
agy.example.com {
    encode zstd gzip

    reverse_proxy 127.0.0.1:8765 {
        flush_interval -1
    }
}
```

### Nginx
```nginx
server {
    listen 443 ssl http2;
    server_name agy.example.com;

    # 대용량 청크 파일 업로드 허용
    client_max_body_size 0;

    location / {
        proxy_pass http://127.0.0.1:8765;
        proxy_http_version 1.1;

        # WebSocket 지원
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";

        # 실시간 토큰 스트리밍을 위한 버퍼링 비활성화 (필수)
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 86400s;

        # 실제 클라이언트 IP 전달
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

> [!IMPORTANT]
> 리버스 프록시 뒤에서 구동할 경우, 무차별 대입 방어(IP 임시 차단)가 올바른 클라이언트 IP를 인식할 수 있도록 `--trusted-proxies 127.0.0.1/32` (또는 환경변수 `AGY_TRUSTED_PROXIES=127.0.0.1/32`)를 설정하세요.

---

## 동작 원리

Antigravity 내부에는 `language_server`라는 독립 바이너리가 포함되어 있습니다. `--standalone` 플래그로 실행하면 로컬 `127.0.0.1`에 웹 인터페이스를 제공합니다.

`agy-server`는 이 바이너리 앞단에서 리버스 프록시로 동작하며 다음을 수행합니다:
- 인증 처리 (PBKDF2 해싱, 쿠키 세션, 무차별 대입 방어).
- 터치 기기를 위한 온더플라이(On-the-fly) JS/CSS 런타임 패치 적용.
- 패치된 번들에 ETag를 붙여 브라우저가 매번 새로 받지 않고 재검증만 하도록 처리.
- 1MB 제한을 우회하는 대용량 파일 청크 스트리밍 업로드 처리.

```
  스마트폰 / 태블릿 / 노트북 브라우저
                │
                ▼ HTTPS (Port 443 / 8765)
  ┌──────────────────────────────────────────────┐
  │ agy-server (리버스 프록시 및 인증)           │
  │  - PBKDF2 세션 관리 및 속도 제한             │
  │  - 청크 스트리밍 파일 업로더 (/uploads)      │
  │  - 실시간 웹 번들 패치 주입 엔진             │
  └──────────────────────┬───────────────────────┘
                         │ localhost
                         ▼
  ┌──────────────────────────────────────────────┐
  │ language_server --standalone                 │
  │  - 공식 Antigravity 코어 및 에이전트 엔진    │
  │  - 터미널, 파일 트리, 아티팩트, 컴포저      │
  └──────────────────────┬───────────────────────┘
                         │ gRPC
                         ▼
                Google CloudCode API
```

---

## 모바일 UX 패치 상세

공식 원격 브릿지든 `agy-server`든, 안티그래비티가 내려주는 웹 번들은 데스크톱용 하나입니다. `agy-server`는 [`internal/patches/registry.go`](internal/patches/registry.go)의 패치로 그 번들을 지나가는 중에 고쳐 씁니다. 레지스트리에는 100개가 넘는 패치가 등록되어 있으며, 터치 UX 개선, 대용량 업로드, 내비게이션, 로그인, 연결 안정성 및 캐시 무효화를 담당합니다. 그중 일부:

| 분류 | 데스크톱 번들 기본 동작 | agy-server 패치 동작 |
| :--- | :--- | :--- |
| **네비게이션** | 모바일 화면에서 프로젝트 `(+)` 버튼 숨김 | 프로젝트 행 우측에 `(+)` 새 대화 생성 버튼 복원 |
| **설정 및 커스터마이징** | 웹 번들 설정 모달에서 Customizations 탭이 제거되어 사이드바가 없는 모바일에서 접근 불가 | 모바일과 데스크톱 모두 설정 모달 내 Customizations 탭 유지 |
| **대화 관리** | 터치 환경에서 삭제, 고정, 보관 불가 | `⋮` 메뉴 및 상단바에 삭제, 고정(Pin), 보관(Archive) 추가 |
| **메시지 액션** | 마우스 호버 시에만 버튼 노출 | 말풍선 우측에 되돌리기(`↶`) 및 복사(`📋`) 상시 표시 |
| **가상 키보드 및 스크롤** | iOS Safari 뷰포트 출렁임, 하단 여백 벌어짐 및 긴 대화 상단 스크롤 시 연쇄 무한 호출 발생 | Visual Viewport 오프셋 실시간 추종, Safe Area 0px 축소, 대화창 레이아웃 고정, CSS 스크롤 앵커링 및 상단 스크롤 가드로 연쇄 호출 차단 |
| **파일 업로드** | 1MB RPC 용량 제한으로 대용량 파일 실패 | 청크 스트리밍 엔드포인트를 통해 디스크로 직접 전송 |
| **터치 반응** | 300ms 탭 딜레이 및 더블탭 확대 발생 | `touch-action: manipulation`으로 즉각적인 터치 반응 보장 |
| **연결 안정성 및 배너** | 재연결 성공 후에도 'Lost connection' 배너가 계속 노출되거나, iOS Safari에서 fetch 스트림 응답이 중간에 멈춰 목록이 비거나 스피너가 계속 도는 현상 | 번들 내장 WebSocket RPC 전송을 기본으로 사용, 하트비트 정상화 감지 시 배너 자동 제거, 네트워크 트래픽 없이 30초 이상 스피너 지속 시 클라이언트 워치독을 통한 자동 복구 |
| **입력 방식** | 모바일 엔터 시 즉시 전송 또는 IME 깨짐; 슬래시 커맨드/칩 존재 시 줄 시작 이동 오작동 | 네이티브 줄바꿈 유지, 엔터/백스페이스 시 한글 IME 조합 보존; 슬래시 커맨드/태그 포함 시 Cmd+Left(macOS) 및 Home(모든 OS) 줄 시작 정상 이동 및 Ctrl+Left 단어 이동 단축키 보존; Cmd/Ctrl+Enter로 전송 |
| **모델 선택** | 모델 탭 시 메뉴가 바로 닫히는 현상 | 모델 탭 시 reasoning effort 서브메뉴 정상 오픈 |
| **컨텍스트 창** | 2.38 전에는 원격 접속에서 컨텍스트 표시기가 보이지 않음. 2.29까지는 구글 플래그 뒤에 숨어 있었고, 2.30부터 2.37까지는 웹 번들에 아예 없으며 "Context and Quota Indicator" 설정도 숨겨져 있음 | 2.30부터 2.37까지 전송 버튼 옆에 사용 비율을 링으로 표시하고, 누르면 시스템 프롬프트, 도구, 대화가 차지한 토큰과 남은 공간을 보여 줌. 기본으로 켜져 있고 설정 > Appearance 맨 위에서 끌 수 있음. 2.38부터는 Antigravity에 기본 기능으로 들어가 이 패치는 적용되지 않음. 아래 설명 참고 |

<p align="center"><img src="docs/assets/context-indicator.png" width="380" alt="휴대폰에서 전송 버튼 옆 컨텍스트 표시기를 연 모습: 256K 중 123.3K 토큰 사용, 시스템 프롬프트, 도구, 대화 메시지, 남은 공간" /></p>

숫자는 언어 서버가 마지막 모델 호출 때 계산한 추정치입니다. 그래서 대화에 응답이 한 번 오면 표시기가 나타나고, 응답이 올 때마다 갱신됩니다. 2.30부터 2.37까지는 **설정 > Appearance > Context and Quota Indicator**를 끄면 숨겨지고, 이 선택은 브라우저에 저장됩니다.

2.38부터는 Antigravity가 같은 자리에 표시기를 직접 그립니다. 누르면 지시문과 도구, 대화, 남은 공간, 모델 할당량을 보여 줍니다. **설정 > Appearance > Advanced Settings > Context and quota indicator**를 켜기 전까지는 꺼져 있고, 이 선택은 서버에 저장되어 모든 브라우저에 적용됩니다.

`agy-server doctor` 명령어로 설치된 번들에 대한 패치 무결성을 진단할 수 있습니다.

---

## CLI 명령어

```
agy-server                      데스크톱 컴패니언 모드, 더 이상 동작하지 않음
agy-server serve                헤드리스 서버 데몬으로 백그라운드 구동
agy-server update               구글 공식 최신 language_server 확인 및 업그레이드
agy-server doctor               패치 무결성 및 시스템 상태 진단
agy-server passwd [password]    웹 접속 비밀번호 설정 및 변경
agy-server sessions [revoke]    활성 세션 목록 조회 또는 모든 기기 로그아웃
agy-server config [flags]       config.json 설정값 관리
```

모든 CLI 플래그는 `AGY_` 접두사가 붙은 환경 변수로도 지정할 수 있습니다 (예: `AGY_PORT=8765`, `AGY_PUBLIC_URL=https://agy.example.com`).

---

## 보안

- **비밀번호 보호**: PBKDF2-SHA256 (200,000회 반복 연산) 단방향 해싱.
- **세션 토큰**: 256비트 암호학적 난수 토큰 사용, 디스크에는 SHA-256 해시만 저장.
- **CSRF 토큰 영속화 및 정규화**: 소유자 전용 권한(`0600`)으로 안전하게 저장되며, 프록시를 통해 정규화 주입되어 서버 재기동 시에도 세션 거부 없이 안전하게 연결을 유지합니다.
- **무차별 대입 방어**: 5회 이상 로그인 실패 시 IP 임시 잠금 (5분~30분).
- **업로드 격리**: 파일 업로드는 지정된 프로젝트 디렉토리 내부로 엄격히 제한되며 경로 조작(`../`) 시도는 즉시 차단됩니다.
- **신뢰할 수 있는 프록시**: Nginx, Caddy, Cloudflare 뒤에서 구동할 경우 `--trusted-proxies`를 지정하여 헤더 위조를 방어합니다.
- **사이드카 UI와 localhost 중계**: Swarm 보드 같은 사이드카 UI는 `/__agy/sidecar/`에서 opaque origin 샌드박스로 열리고, `/__agy/api/loopback-fetch`와 `/__agy/api/oauth-callback`은 localhost 미리보기와 OAuth 리다이렉트를 중계합니다. 세 경로 모두 로그인이 필요하며, 경계는 [SECURITY.md](SECURITY.md)에 정리되어 있습니다.

---

## 자주 묻는 질문 (FAQ)

**구글이 공식 원격을 내놨는데도 이게 필요한가요?**  
공식 모바일 웹 UI가 불편하거나, 구글 서버를 중계로 쓰지 않고 내 비밀번호로 접근을 통제하고 싶을 때만 필요합니다. 한 머신에서 양쪽을 동시에 쓸 수 있고, 이 프로젝트가 공식 브릿지를 끄지도 않습니다.

**리눅스에 Antigravity 데스크톱 GUI 프로그램이 설치되어 있어야 하나요?**  
아닙니다. `agy-server`는 GUI 없이 코어 `language_server` 바이너리만 독립적으로 구동합니다.

**구글이 Antigravity를 업데이트하면 패치가 깨지나요?**  
패치는 단순 변수명이 아닌 AST 구조 패턴을 매칭하는 적응형 정규식을 사용합니다. `agy-server update`를 실행하면 공식 업데이트를 안전하게 반영할 수 있습니다.

**내 코드가 제3자 서버를 경유하나요?**  
아닙니다. 모든 트래픽은 사용자의 브라우저와 서버 인스턴스 간에 직접 암호화 통신됩니다. 외부 통신은 `language_server`가 구글 공식 API와 통신하는 것이 유일합니다.

---

## 라이선스

[Apache-2.0](LICENSE). Not affiliated with or endorsed by Google. See [DISCLAIMER.md](DISCLAIMER.md).
