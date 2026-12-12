# D-062 Notion·Slack 연결은 채팅 세션에는 그대로, 연동을 고른 자동화 태스크 실행에는 읽기 전용으로만 주입된다

- 상태: 확정
- 출처: REQ-07-124 (docs/spec/07-automation-platform.md, worker main 69cb0af9) · 날짜 2026-11-20
  - Sam 기록: 확인: 불일치 — Sam 분류 코드 버그, worker bug a537b4ab(2026-11-20)
  - 개정: Sam 2026-12-08 W1 ② — 사람이 고른 태스크는 노션·슬랙을 읽기 전용으로 읽을 수 있게 함(REQ-07-124 개정). 결정층 반영은 Sam 2026-12-12 DL1
- 동작:
  - 프로젝트에 Notion이나 Slack이 연결돼 있으면 그 프로젝트의 채팅 세션에는 해당 MCP 서버와 인증 정보가 주입된다
  - 자동화 태스크는 고른 연동만, 토큰 없이 Worker 읽기 전용 프록시로 주입된다(웹훅 실행은 제외). 그 밖의 세션(위임 카드 등)에는 주입되지 않는다
  - 고정 테스트는 handlers 진입점 쪽(채팅이 아닌 세션 names=nil → 주입 없음)만 고정한다. 채팅·태스크를 고르는 판단(claude.ProcessManager.mcpIntegrations)은 export되지 않아 main의 REQ-07-124 테스트가 지킨다
- 범위 밖: 회의록 읽기(REQ-07-058)
- 고정 테스트: tests/backend/handlers/fixed_d062_test.go::TestFixed_D062_IntegrationsChatOnly
