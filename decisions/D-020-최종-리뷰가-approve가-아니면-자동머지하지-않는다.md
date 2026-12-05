# D-020 최종 리뷰가 approve가 아니면 자동머지하지 않는다

- 상태: 확정
- 출처: REQ-04-013 (docs/spec/04-verify-gate-merge.md, worker main 69cb0af9) · 날짜 2026-11-19
  - Sam 기록: 확인: 불일치 — Sam 분류 코드 버그, worker bug f0898100(2026-11-19)
- 동작:
  - 최종 리뷰 판정이 approve로 확인되지 않은 에픽은 자동머지하지 않는다
- 범위 밖: 최종 리뷰가 approve일 때 남은 다른 자동머지 조건
- 고정 테스트: tests/backend/handlers/fixed_d020_test.go::TestFixed_D020_FinalReviewMustApprove
