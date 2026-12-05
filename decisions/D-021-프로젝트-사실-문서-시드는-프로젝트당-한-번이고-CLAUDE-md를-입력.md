# D-021 프로젝트 사실 문서 시드는 프로젝트당 한 번이고 CLAUDE.md를 입력으로 쓰지 않는다

- 상태: 확정
- 출처: REQ-05-003 (docs/spec/05-learning-reuse.md, worker main 69cb0af9) · 날짜 2026-11-20
  - Sam 기록: 확인: 불일치 — Sam 분류 코드 버그, worker bug d8c06e25(2026-11-20)
- 동작:
  - 문서에서 프로젝트 사실을 뽑는 시드는 프로젝트마다 한 번만 실행되고, ARCHITECTURE.md는 입력에 들어가며 CLAUDE.md는 들어가지 않는다
- 범위 밖: 방향·계획에서의 추출(REQ-05-002)
- 고정 테스트: tests/backend/handlers/fixed_d021_test.go::TestFixed_D021_SeedOncePerProjectArchitectureNotClaudeMD
