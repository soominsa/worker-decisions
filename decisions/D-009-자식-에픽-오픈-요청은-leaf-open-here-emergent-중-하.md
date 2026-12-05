# D-009 자식 에픽 오픈 요청은 leaf · open-here · emergent 중 하나로 판정한다

- 상태: 확정
- 출처: REQ-02-043 (docs/spec/02-delegation-planning.md, worker main 69cb0af9) · 날짜 2026-11-20
  - Sam 기록: 확인: 불일치 — Sam 분류 코드 버그, worker bug 141badf1(2026-11-20)
- 동작:
  - 오픈 요청은 조상 판정으로 leaf(직접 구현), open-here(자식 에픽 오픈), emergent(상위로 올림) 중 하나가 되며, 판정이 갈리면 emergent, open-here, leaf 순으로 우선한다
- 범위 밖: 판정 프롬프트 내용
- 고정 테스트: tests/backend/handlers/fixed_d009_test.go::TestFixed_D009_OpenRequestVerdictPriority
