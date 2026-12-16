# Live Checks Requirements Checklist: XEN-027

**Purpose**: requirement quality for reachability, following and the folded line
**Created**: 2026-12-16
**Feature**: [spec.md](../spec.md)

## Requirement Completeness

- [x] CHK001 Is every function form a script can use classified as inline or named? [Completeness, Spec §FR-002] — unnamed positions fall under inline, computed keys and constructors included
- [x] CHK002 Is the fate of a check that runs unlisted specified? [Completeness, Spec §FR-005]
- [x] CHK003 Is the current line defined for a step with no Running check and for one with no checks? [Completeness, Spec §FR-006]

## Requirement Clarity

- [x] CHK004 Is "reads a function's text" listed with concrete forms? [Clarity, Spec §FR-004]
- [x] CHK005 Is "last" defined by list order, not by time? [Clarity, Spec §FR-006]
- [x] CHK006 Is the folded line's text, place and first state specified? [Clarity, Spec §FR-008]

## Requirement Consistency

- [x] CHK007 Is the relation to XEN-026 FR-013 and FR-015 stated without conflict? [Consistency, Spec §FR-001, §FR-005] — narrowed and reused, respectively
- [x] CHK008 Do the area's scroll rules leave the results list's own following unchanged? [Consistency, Spec §FR-006, Assumptions]

## Scenario and Edge Case Coverage

- [x] CHK009 Are cycles, shared names and definitions stored as text addressed? [Coverage, Spec §Edge Cases]
- [x] CHK010 Is the state between two steps, with none Running, addressed? [Edge Case, Spec §Edge Cases]
- [x] CHK011 Is it specified what happens when opening a folded line moves the current line out of view? [Edge Case, Spec §FR-007]
- [x] CHK012 Are skipped steps covered by the folding rule? [Coverage, Spec §US3]

## Non-Functional Requirements

- [x] CHK013 Are keyboard and assistive technology requirements specified for the folded line? [Accessibility, Spec §FR-009]
- [x] CHK014 Is masking of secrets in labels addressed? [Security, Spec §FR-001] — unchanged
- [x] CHK015 Can SC-001 to SC-004 be measured objectively? [Measurability, Spec §Success Criteria]

## Dependencies & Assumptions

- [x] CHK016 Is the limit on evaluated source text documented? [Assumption, Spec §Assumptions]
- [x] CHK017 Are the unchanged areas (stored runs, exports, MCP, counts) listed? [Scope, Spec §Assumptions]
