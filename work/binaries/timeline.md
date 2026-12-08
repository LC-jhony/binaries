# Timeline (append-only)

## 2026-12-06T20:08:58-05:00 | lead | init
- action: case-init
- command_or_ref: skills/scripts/case-init.sh
- result_summary: case directory created; scope ready_for_act=true
- artifacts: [scope.md, workitems.md]
- evidence_ids: []
- decision_delta: [case_initialized]
- carry_forward_refs: [scope.md]
- next: open PRIMARY SKILL.md and ACT within scope

## 2026-12-07T01:10:00Z | lead | triage
- action: master-route + case-init + case-guard + open PRIMARY SKILL.md
- command_or_ref: skills/scripts/master-route.sh; skills/scripts/case-init.sh; skills/scripts/case-guard.sh
- result_summary: PRIMARY=reverse-engineering/SKILL.md (R0); auth granted; offline; scope ready
- artifacts: [scope.md, workitems.md, evidence/E-001.md, evidence/E-002.md]
- evidence_ids: [E-001, E-002]
- decision_delta: [route=R0, phase=init->triage]
- carry_forward_refs: [scope.md]
- next: static analysis with source-level anchors

## 2026-12-07T01:12:00Z | lead | static
- action: traced versions.json -> plan -> build/mirror -> publish -> manifest -> Lair; swept "lair" references
- command_or_ref: grep -rn "lair"; sed -n on plan.go/manifest.go/github.go/build-php-macos.yml
- result_summary: 205 "lair" occurrences in 58 original files; Lair is the consumer of signed manifests
- artifacts: [evidence/E-003.md, evidence/E-004.md]
- evidence_ids: [E-003, E-004]
- decision_delta: [phase=triage->static, findings=F-001/F-002/F-003]
- carry_forward_refs: [E-002, scope.md]
- next: offline dynamic verification

## 2026-12-07T01:11:25Z | lead | dynamic
- action: offline tooling checks and lair-package.json reproduction
- command_or_ref: go -C tools/lairrel test ./...; jq empty; bash -n; jq -n (workflow expression)
- result_summary: all offline checks passed; no network/publish operations executed
- artifacts: [evidence/E-005.md, evidence/dynamic-checks.txt]
- evidence_ids: [E-005]
- decision_delta: [phase=static->dynamic, network=offline held]
- carry_forward_refs: [E-003, E-004]
- next: synthesis via docs-generator

## 2026-12-07T01:20:00Z | lead | synthesis
- action: wrote reverse-engineering report with Evidence -> Finding -> Path and ran case review
- command_or_ref: docs-generator; python3 skills/case-review/scripts/review_case.py work/binaries --verify-hashes --strict
- result_summary: report delivered under work/binaries/report/
- artifacts: [report/2026-12-06_reverse-binaries-report.md]
- evidence_ids: [E-001, E-002, E-003, E-004, E-005]
- decision_delta: [phase=dynamic->synthesis]
- carry_forward_refs: [scope.md, timeline.md]
- next: handoff
