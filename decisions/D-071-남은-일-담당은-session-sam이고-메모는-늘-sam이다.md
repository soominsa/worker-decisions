# D-071 남은 일 담당은 session|sam이고 메모는 늘 sam이다

- 상태: 확정
- 출처: REQ-07-161 (docs/spec/07-automation-platform.md, worker main f8eb1474) · plans/102 CL2 (Sam 2026-12-14), plans/79 §17.3 (2026-11-25)
  - 대체: D-045 (뒤 결정으로 동작이 바뀜, Sam 2026-12-15 DL4 ①)
- 동작:
  - 남은 일의 담당은 session 또는 sam이다. 대화가 등록한 남은 일(chat·plan 출처)은 담당을 비우면 session이다. 메모(직접 입력 등 원장이 아닌 출처)는 늘 sam이다: 비우면 sam이고, session으로 만들면 거절한다. 다른 값도 거절한다
- 범위 밖: 화면 표시
- 고정 테스트: tests/backend/db/fixed_d071_test.go::TestFixed_D071_OwnerSessionOrSamMemoIsSam
