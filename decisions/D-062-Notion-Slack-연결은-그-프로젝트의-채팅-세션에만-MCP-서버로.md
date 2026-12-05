# D-062 Notion·Slack 연결은 그 프로젝트의 채팅 세션에만 MCP 서버로 주입된다

- 상태: 확정
- 출처: REQ-07-124 (docs/spec/07-automation-platform.md, worker main f9f52599) · 날짜 2026-11-20
  - Sam 기록: 확인: 불일치 — Sam 분류 코드 버그, worker bug a537b4ab(2026-11-20)
- 동작:
  - 프로젝트에 Notion이나 Slack이 연결돼 있으면 그 프로젝트의 채팅 세션에만 해당 MCP 서버와 인증 정보가 주입되고, 다른 종류의 세션에는 주입되지 않는다
- 범위 밖: 회의록 읽기(REQ-07-058)
- 고정 테스트: tests/backend/handlers/fixed_d062_test.go::TestFixed_D062_IntegrationsChatOnly
