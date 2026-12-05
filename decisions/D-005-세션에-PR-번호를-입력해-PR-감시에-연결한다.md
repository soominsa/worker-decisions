# D-005 세션에 PR 번호를 입력해 PR 감시에 연결한다

- 상태: 확정
- 출처: REQ-01-051 (docs/spec/01-chat.md, worker main 69cb0af9) · 날짜 2026-11-20
  - Sam 기록: 이전: 불일치 — Sam 분류 코드 버그, worker bug 6a669d8e(2026-11-20)
- 동작:
  - 프로젝트가 GitHub에 연결돼 있으면 사용자는 세션에 PR 번호만 입력해 연결하고, 연결이 없는 프로젝트에는 번호 입력 대신 GitHub 연결 안내를 보여 준다
- 범위 밖: PR 이벤트 폴링·알림 등급(07 영역)
- 고정 테스트: tests/frontend/src/components/Sidebar/fixed_d005.test.jsx::D-005 PR link by number only when GitHub is connected
