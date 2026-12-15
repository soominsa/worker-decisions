# 결정과 코드가 맞지 않는 곳 (Sam 몫)

기준: worker main 69cb0af9. `scripts/decisions-overlay-check.sh`로 고정 테스트를 이 main에 겹쳐 돌렸다. 돌린 54개는 모두 통과했고, 나머지 8개는 아래 "안정 진입점 없음"으로 건너뛰었다.

## 1. 결정 동작과 코드가 어긋난 것: 9개 (manifest의 `skip: conflict`, 2026-12-15 main f8eb1474)

첫 업로드 직전 겹쳐 실행에서 실패했다. 모두 12-12 이후 Sam이 정한 뒤 결정으로 동작이 바뀐 것이라 코드 회귀가 아니다. 돌리지 않는다. Sam 2026-12-15 DL4 ①로 지금 REQ 문구의 새 결정 D-063~D-071로 대체했다(옛 9개는 `상태: 대체됨: D-0xx`, 아래 표 순서대로 D-063·064·065·067·069·070·066·068·071).

| 결정 | REQ | 옛 동작 | 바꾼 뒤 결정 (main 커밋) |
|---|---|---|---|
| D-027 | REQ-07-012 | 하단 '할 일' 배지 | 하단 내비 이름 '지도'(plans/96 W3, 7b42b55e 12-13) |
| D-028 | REQ-07-013 | `badgeState`로 열린 항목 우선순위 색 | 내 차례 세 띠·한 함수(`myTurnBadge`)로 셈(plans/96 MT6·MT7, 76ef93e4 12-13) |
| D-029 | REQ-07-014 | `badgeState` 5분 깜빡임 | D-028과 같음 |
| D-039 | REQ-07-136 | 끝낸 대화(`finishedIds`)는 맨 뒤 | 작업 상태를 서버가 계산, 손 표시 없음(plans/102 WS1, e291b934 12-14) |
| D-041 | REQ-07-138 | [내려놓기] → [나중에로]·[끝냄] | D-039와 같음(손 표시 메뉴 없음) |
| D-042 | REQ-07-139 | '나중에' 칸과 [작업 중으로] | D-039와 같음(●작업 중·대기) |
| D-037 | REQ-07-134 | 대화 작업 상태 active/later/none을 손으로 둠 | D-039와 같음(`SetSessionWorkState` 없음) |
| D-040 | REQ-07-137 | [계속]이 활동 시각을 다시 셈 | D-039와 같음 |
| D-045 | REQ-07-161 | 담당 없이 만든 남은 일은 session 담당 | 메모(담당 대화 없는 남은 일)는 sam 담당(plans/102 CL2, e291b934 12-14) |

## 2. 안정 진입점 없음: 8개 (manifest의 `skip: no-stable-entry`와 같은 수)

고정 테스트는 export된 진입점(HTTP 핸들러, DB 공개 함수, export 함수)만 쓴다(plans/73 I-3). 겹쳐 실행 스크립트는 `package <pkg>_test`가 아닌 Go 고정 테스트를 "진입점 위반"으로 실패시킨다. 아래 8개 결정은 그 동작에 닿는 export 진입점이 아직 없다. 그래서 고정 테스트는 돌리지 않고(내부 패키지 판은 참고용으로 `tests/`에 남겨 둠) 표에 "건너뜀(안정 진입점 없음)"으로 보고한다. 정할 것은 3단계(또는 Sam)가 아래 진입점을 export하는지, 아니면 이 결정을 다른 방식으로 고정하는지다.

| 결정 | REQ | 지금 동작이 사는 곳 | 시도한 export 경로와 안 된 이유 | 필요한 진입점 |
|---|---|---|---|---|
| D-009 | REQ-02-043 | classifyOpenRequest (내부) | POST /api/epics는 플래너 턴까지만 간다. composite 카드의 오픈 요청 판정은 칸반 디스패치 루프(StartDispatcher, 멈출 수 없는 goroutine) 안에서만 불린다 | ExecPipelineHandler에 오픈 요청 판정 1회 실행(예: ClassifyOpenRequest(card)) 또는 디스패처 1틱 실행 |
| D-010 | REQ-02-049 | checkPingPongGuard (내부) | D-009와 같은 디스패치·판정 경로에서만 불린다. 승인(POST /api/epics/{id}/approve)은 카드를 만들 뿐 composite 판정까지 가지 않는다 | 디스패처 1틱 또는 상·하향 판정 1회 실행 export |
| D-013 | REQ-03-013 | spawnEpicCard (decideCard의 spawn 판정) | dev_lead 판정은 StartEpicWatcher의 무거운 ticker 안의 sweepCardDecisions에서만 돈다. 멈출 수 없는 goroutine이라 테스트가 정리하지 못한다 | SweepCardDecisions(1회) 또는 DecideCard(card) export |
| D-014 | REQ-03-016 | decideCard의 재질의·기본 방향 | D-013과 같다 | D-013과 같음 |
| D-018 | REQ-04-002 | escalatePreMergeFailure (sweepAwaitingMerge) | 머지 전 빌드 판정과 시간 한도 재시도는 awaiting_merge ticker에서만 돈다. GET /api/epics/{id}의 gate_hold는 품질 게이트만 보이고 머지 전 빌드는 보이지 않는다 | SweepAwaitingMerge(1회) export 또는 머지 전 검증 결과 조회 API |
| D-021 | REQ-05-003 | seedProjectFactsFromDocs | 시드의 LLM 호출 함수가 providerMgr.StrictTextPrintFunc(실제 CLI) 하나뿐이고 바꿀 자리가 없다. 에픽 착수 경로로 들어가면 실제 CLI를 부른다 | 판정용 print 함수 주입 자리(예: SetPrintFunc) |
| D-022 | REQ-05-089 | specPeriodicDue·specPeriodicProtected | HandleSpecPeriodic(수동 버튼)은 export지만, 머지 큐가 켜진 repo 기획서 프로젝트·판정 턴·갱신 커밋까지 모두 돌고 시각은 내부 시계를 쓴다 | 보호 REQ 판정과 새벽 점검 시각 판정 export 또는 시계 주입 |
| D-023 | REQ-05-083 | sweepBugAutoFix | 버그 자동 발주는 StartEpicWatcher ticker에서만 돈다(멈출 수 없는 goroutine) | SweepBugAutoFix(1회) export |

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
