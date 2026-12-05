# D-013 dev_lead는 필요한 카드를 스스로 새로 발주한다

- 상태: 확정
- 출처: REQ-03-013 (docs/spec/03-delegation-execution.md, worker main f9f52599) · 날짜 2026-11-20, 2026-11-24
  - Sam 기록: 확인: 일치 — 2026-11-20 Sam 분류 코드 버그(a71abe14, 의존 누락)는 고쳐짐 / 미발주 예외는 Sam 분류: 기획서를 코드에 맞춤(2026-11-24, worker bug 459fa042)
- 동작:
  - dev_lead가 spawn을 고르면 판정에 담긴 제목·역할·명세·의존으로 새 카드가 같은 에픽에 발주된다. 예외로 발주하지 않는 경우: 로컬 에픽 사이드카 정책이 spawn을 막을 때(중간 판정은 카드 안 진행 지시, 결과 검수는 accept로 바꿔 카드 게이트로 판정), 제목·명세가 비었거나 의존을 이 에픽 카드로 해석하지 못할 때(중간 판정은 카드 안 진행 지시, 결과 검수는 revise 라운드). 같은 제목의 미완료 카드가 이미 있으면 새로 만들지 않고 그 카드를 발주된 것으로 본다
- 범위 밖: 착수 시 계획 카드 발주(02 REQ-02-037)
- 고정 테스트: tests/backend/handlers/fixed_d013_test.go::TestFixed_D013_SpawnCreatesCardOnce
