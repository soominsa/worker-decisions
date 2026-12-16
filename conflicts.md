# 결정과 코드가 맞지 않는 곳 (Sam 몫)

기준: worker main 69cb0af9. `scripts/decisions-overlay-check.sh`로 고정 테스트를 이 main에 겹쳐 돌렸다. 2026-12-16(Sam DL5) 16개로 줄인 뒤: 돌린 14개는 모두 통과했고, D-018·D-022는 아래 "안정 진입점 없음"으로 건너뛴다.

## 1. 결정 동작과 코드가 어긋난 것: 0개

12-15에 어긋났던 9개(D-027~D-045 일부)와 그 대체 결정 D-063~D-071은 12-16 DL5로 결정층에서 내렸다(기능·화면 세부). 이력은 b1d1628.

## 2. 안정 진입점 없음: 2개 (manifest의 `skip: no-stable-entry`와 같은 수)

고정 테스트는 export된 진입점(HTTP 핸들러, DB 공개 함수, export 함수)만 쓴다(plans/73 I-3). 겹쳐 실행 스크립트는 `package <pkg>_test`가 아닌 Go 고정 테스트를 "진입점 위반"으로 실패시킨다. 아래 2개 결정은 그 동작에 닿는 export 진입점이 아직 없다. 그래서 고정 테스트는 돌리지 않고(내부 패키지 판은 참고용으로 `tests/`에 남겨 둠) 표에 "건너뜀(안정 진입점 없음)"으로 보고한다. 정할 것은 3단계(또는 Sam)가 아래 진입점을 export하는지, 아니면 이 결정을 다른 방식으로 고정하는지다.

| 결정 | REQ | 지금 동작이 사는 곳 | 시도한 export 경로와 안 된 이유 | 필요한 진입점 |
|---|---|---|---|---|
| D-018 | REQ-04-002 | escalatePreMergeFailure (sweepAwaitingMerge) | 머지 전 빌드 판정과 시간 한도 재시도는 awaiting_merge ticker에서만 돈다. GET /api/epics/{id}의 gate_hold는 품질 게이트만 보이고 머지 전 빌드는 보이지 않는다 | SweepAwaitingMerge(1회) export 또는 머지 전 검증 결과 조회 API |
| D-022 | REQ-05-089 | specPeriodicDue·specPeriodicProtected | HandleSpecPeriodic(수동 버튼)은 export지만, 머지 큐가 켜진 repo 기획서 프로젝트·판정 턴·갱신 커밋까지 모두 돌고 시각은 내부 시계를 쓴다 | 보호 REQ 판정과 새벽 점검 시각 판정 export 또는 시계 주입 |

## 3. 첫 실행 뒤 고친 고정 테스트

처음 돌렸을 때 실패해서 고친 고정 테스트가 있다(D-001, D-003, D-033, D-059). 고친 이유와 근거 문장은 manifest.yaml의 `fix_basis`에 적었다. 모두 픽스처나 단언 방식 문제였고, 결정의 동작을 코드에 맞춰 바꾼 것은 없다.

- D-059(REQ-07-173): 문서의 원시 `<script>`가 비교 카드 안에 이스케이프되지 않고 들어간다. CSP로 실행되지는 않으므로 결정 위반은 아니고, worker 버그 ce7fa363으로 등록했다.

- 2026-12-15 첫 업로드 직전(main f8eb1474): 결정 동작은 그대로 두고 사라진 진입점·입력만 맞췄다.
  - 에픽·버그 상태 쓰기가 `TransitionEpic`·`TransitionBug` 하나로 합쳐짐(plans/97 5단계, debbc479 12-13) → 18개 파일. done은 `MarkEpicDoneWithLandingSHAs`
  - `SetEpicPaused` → `SetEpicPause(id, db.PauseManual)` (D-015), `NewInteropHandler` 인자 변경(상호운용 제거 RM9, D-062)
  - 로드맵 `deploy_hold` 상태 제거(plans/102 CL1): D-025는 paused 로드맵으로, D-032는 그 줄만 뺌
  - 관제 보드 s4(끝남) 칸 제거(WS1): D-046은 s1~s3만 확인, D-046·D-056은 손 작업 상태 설정 줄을 뺌

## 4. 표본 변이 확인(이전 판)

대상 코드의 핵심 분기를 일부러 깨서 고정 테스트가 잡는지 표본으로 봤다.
- D-012, D-022, D-028: 3/3 잡음(이전 판 기준)
- D-012: 외부 테스트로 바꾼 뒤에도 다시 확인함(완료 보고 참고)
- D-022: 지금은 건너뜀
