# worker-decisions — 결정층 초안 (plans/73 I-2·I-3)

Sam의 확정 결정 원문과 결정마다 하나씩 둔 고정 테스트다. 올릴 곳은 **soominsa/worker-decisions**(공개, judasowelu와 별개 계정)다. 공개라 누구나 읽을 수 있고, 쓰기는 soominsa 계정만 한다(plans/73 X1 개정 — Worker는 포크해서 쓰이므로 포크도 토큰 없이 같은 결정으로 검사한다, Sam 12-12 TK2). 이 Worker가 다른 저장소를 쓰려면 설정 `openexec.decisions_repo`를 바꾼다. 이 초안은 worker main 69cb0af9 기준이며, worker 기계의 `data/decisions-draft/`에서 만들었다.

## 구성

| 경로 | 무엇 |
|---|---|
| `decisions/D-0NN-<제목>.md` | 결정 원문 16개. 칸: 상태(확정), 출처(REQ·날짜·Sam 기록), 동작, 범위 밖, 고정 테스트. 고치지 않고 새 결정으로 대체한다(`상태: 대체됨: D-0xx`) |
| `tests/<worker와 같은 경로>/fixed_d0NN_test.go`, `tests/frontend/src/…/fixed_d0NN.test.js(x)` | 결정마다 고정 테스트 1개. 자기 완결이고(헬퍼는 그 파일 안), 이름은 `TestFixed_D0NN_…` / `it('D-0NN …')` |
| `manifest.yaml` | 결정 → 테스트 파일·이름·대상 패키지·러너. Go 고정 테스트는 `package <pkg>_test`(외부 테스트)만 실행한다. 겹쳐 실행 스크립트는 다른 패키지를 "진입점 위반"으로 실패시킨다. export 진입점이 아직 없는 결정은 `skip: no-stable-entry`로 표시하고 실행하지 않는다(`entry: internal`, conflicts.md 2절). `basis`는 고정하는 동작, `fix_basis`는 첫 실행 뒤 테스트를 고친 근거다 |
| `candidates.md` | R-a 키워드 후보(보안·데이터 손실·사람 확인). Sam이 고를 목록이며, 결정 파일로는 만들지 않았다 |
| `conflicts.md` | 결정과 코드가 어긋난 것(0개), 안정 진입점이 없어 건너뛴 결정(8개)과 각각 필요한 진입점 |

## 무엇을 고정하나 (Sam 2026-12-16 DL5~DL7, plans/73 R-a 개정)

결정층에는 **Worker 정체성·안전의 핵심 규칙**만 둔다 — 어기면 게이트 우회·권한 사고·돈·데이터 손실·사람 확인 생략으로 번지는 것. 기능·화면 세부(배지 색, 첫 화면, 섹션 순서, 전송 방식 등)는 두지 않는다. 그런 결정을 고정하면 버그 수정·리팩터마다 결정층 대체가 필요해지기 때문이다(12-16 첫 막음이 결정 위반이 아니라 내부 함수 이름 변경이었다).

- 남긴 16개: D-002 세션당 실행 하나 · D-004 메인 체크아웃 브랜치 변경 우회 차단 · D-006 플래너는 코드를 쓰지 않음 · D-011 종료 에픽 카드 재개 금지 · D-012 한쪽 선택 충돌은 사람이 · D-016 스킵할 수 없는 죽은 멈춤은 사람에게 · D-017~D-020 자동머지 조건 · D-022 보호 REQ는 사람만 고침 · D-026 종료는 원본을 바꾸지 않음 · D-033 승인 목록 밖 자동 진행 금지 · D-058 태스크는 세션 작업 트리에서 · D-061 하루 예산 몫에서 멈춤 · D-062 외부 연동은 채팅 세션에만.
- 내린 55개(현행 46 + 이미 대체된 9): D-001·003·005·007~010·013~015·021·023~025·027~032·034~057·059·060·063~071. 파일은 이 커밋 전 이력(b1d1628)에 있다. 45개는 그 REQ에 worker 저장소 일반 테스트가 이미 있어(기획서 `- 테스트:` 줄) 옮기지 않았고, 일반 테스트가 없던 D-024(REQ-06-073)는 worker 저장소 일반 테스트로 옮겼다(DL6).
- 고정 테스트는 규칙만 본다(DL7): 내부 함수·응답 코드·문구를 단언하지 않는다. 이번에 D-011(409 → 거절), D-058(변경 없는 작업 트리 정리 단언 뺌)을 줄였다.
- 새 결정을 넣을 기준도 같다. Sam 결정 기록이 있다는 것만으로 넣지 않는다.

## 확인 (worker 기계)

```
bash scripts/decisions-overlay-check.sh <이 디렉터리>      # worker 저장소에서 실행
```

이 스크립트는 main의 임시 워크트리에 `tests/`를 겹쳐 놓고, manifest에 적힌 테스트만 돌린 뒤 결과를 표로 보여 준다. 같은 경로의 파일이 이미 있으면 겹치지 않고 거부한다. 임시 워크트리는 실패해도 지운다. 3단계에서는 머지 큐 게이트가 같은 방식으로 이 저장소를 읽어 겹쳐 실행한다.

## Sam이 자기 기기에서 올리는 방법

1. worker 호스트의 `/home/sam/projects/worker/data/decisions-draft/worker-decisions.bundle`을 자기 기기로 복사한다.
2. 아래를 실행한다.

```
git clone worker-decisions.bundle worker-decisions
cd worker-decisions
git remote set-url origin git@github.com:soominsa/worker-decisions.git   # 또는 https://github.com/soominsa/worker-decisions.git
git push -u origin main
```

3. (선택) worker 기계에서 다시 확인한다: `git bundle verify worker-decisions.bundle`, 그리고 위의 겹쳐 실행.

## 원칙 (R-e·R-f·X3)

- 결정층은 worker가 **쓸 수 없는** 곳에 두고, worker는 읽기만 한다. 이 기계(호스트·컨테이너·config.yaml·DB)에는 soominsa 계정의 쓰기 자격(비밀번호·2FA·쓰기 토큰)을 두지 않는다. 이 초안 저장소에도 remote를 넣지 않았다(`git remote` 결과가 비어 있다).
- push는 Sam이 자기 기기에서 한다. 첫 업로드를 worker가 대신하는 예외(plans/89 §6.6 — 1일짜리 쓰기 토큰을 설정 → 토큰 화면으로 받고, 쓴 뒤 바로 지우는 방식)는 그 절의 조건을 따로 지킬 때만 쓴다. 이 초안 작업에서는 쓰지 않았다.
- 읽기에는 토큰이 필요 없다(공개 저장소). 읽기 토큰은 포크가 자기 결정층을 비공개 저장소로 둘 때만 설정 → 토큰에 넣는다.
