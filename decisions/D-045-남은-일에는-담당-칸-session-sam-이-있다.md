# D-045 남은 일에는 담당 칸(session|sam)이 있다

- 상태: 대체됨: D-071
- 출처: REQ-07-161 (docs/spec/07-automation-platform.md, worker main 69cb0af9) · 날짜 2026-11-25
  - Sam 기록: 목적: 세션이 할 일과 Sam이 할 일을 나눠, Sam 몫은 관제 보드의 'Sam이 할 것'에 모은다(plans/79 §17 / 담당이 sam인 항목도 그 세션의 남은 일이라 턴 주입에 들어가지만 '[Sam 담당 — 세션이 하지 않음]'이 붙고, 관제 보드에서는 S1에 가고 S2 세션 행에는 빠지며, S4 '끝남' 판정의 열린 남은 일에는 센다 / 3 Sam 결정(2026-11-25)으로 추가
- 동작:
  - 남은 일의 `owner`는 session(기본) 또는 sam이다. `worker todo add --owner sam`(원장 API `owner`)으로 정하고, 다른 값은 400이다. 칸이 생기기 전 항목은 session이다. 담당이 sam인 항목도 그 세션의 남은 일이라 턴 주입에 들어가지만 '[Sam 담당 — 세션이 하지 않음]'이 붙고, 관제 보드에서는 S1에 가고 S2 세션 행에는 빠지며, S4 '끝남' 판정의 열린 남은 일에는 센다. 마이그레이션은 `kanban_cards`에 `todo_owner`(DEFAULT 'session')만 더한다
- 범위 밖: 담당 바꾸기(PATCH), 화면 표시(2단계)
- 고정 테스트: tests/backend/db/fixed_d045_test.go::TestFixed_D045_TodoOwnerSessionOrSam
