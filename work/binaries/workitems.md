# Work Items

| ID | title | role | targets | surface | status | evidence | notes |
|----|-------|------|---------|---------|--------|----------|-------|
| WI-001 | Establish scope and auth | lead | case | process | done | scope.md | case-init offline-sample; ready_for_act=true; case-guard OK |
| WI-002 | Triage: identify target type, hash and equivalent import anchors | lead | repository | source | done | E-001, E-002 | No compiled target; source-level anchors recorded |
| WI-003 | Map data flow and locate "lair" identity references | lead | repository | source/ci | done | E-003, E-004 | 205 occurrences in 58 original files; lair embedded in metadata |
| WI-004 | Offline dynamic verification and report | lead | tools/lairrel, scripts | source | done | E-005 | tests, jq, bash -n, lair-package.json reproduction |
| WI-005 | Case review and anonymized field journal | lead | case | process | done | report/2026-12-06_reverse-binaries-report.md | pending review_case.py |

## Coverage
- [x] Recon/analysis complete for in_scope assets
- [x] Critical/High candidates triaged (or N/A for pure RE)
- [x] Validated findings have Evidence (E-*)
- [x] Path documented (callflow)
- [x] Timeline continuous across major phases
- [x] Report via docs-generator
- [x] field-journal anonymized

## Refs
- skills/ops/timeline-workitem.md
- skills/ops/evidence-finding-path.md
