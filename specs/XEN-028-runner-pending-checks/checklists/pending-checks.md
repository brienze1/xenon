# Pending Checks Checklist: Runner results list pending library checks

**Purpose**: Test the requirements for listing, request colours and the finished row
**Created**: 2026-12-16
**Feature**: [spec.md](../spec.md)

## Requirement Completeness

- [x] CHK001 Are all the ways a library's text can be read listed? [Completeness, Spec §FR-001]
- [x] CHK002 Is it defined which values are used, and at which moments? [Completeness, Spec §FR-001, §FR-007]
- [x] CHK003 Is masking of listed text required? [Completeness, Spec §FR-008]
- [x] CHK004 Is every step state of a finished row defined, including a request never sent? [Completeness, Spec §FR-012]

## Requirement Clarity

- [x] CHK005 Is the text shown for a partly known and for an unknown name defined? [Clarity, Spec §FR-004]
- [x] CHK006 Is the order in which a running check finds its line unambiguous? [Clarity, Spec §FR-005]
- [x] CHK007 Are the limits given as numbers? [Clarity, Spec §FR-006, §FR-009] — the amount of work is in plan.md, Constraints
- [x] CHK008 Is "no response" distinct from an error status? [Clarity, Spec §FR-010]

## Requirement Consistency

- [x] CHK009 Are the changes to XEN-027's rules stated as replacements? [Consistency, Spec §FR-002]
- [x] CHK010 Do the running and finished rows use the same state words? [Consistency, Spec §FR-012, §SC-005]

## Scenario and Edge Case Coverage

- [x] CHK011 Are missing, disabled, invalid, recursive and oversized libraries addressed? [Coverage, Spec §Edge Cases]
- [x] CHK012 Are stopped rows and runs stored by earlier versions addressed? [Coverage, Spec §FR-013, US3]
- [x] CHK013 Is it defined what happens to checks beyond the listed ones? [Coverage, Spec §FR-005, §SC-002]

## Non-Functional and Scope

- [x] CHK014 Is it required that listing never runs the user's code or changes a result? [Safety, Spec §FR-009]
- [x] CHK015 Is the time to list measurable? [Measurability, Spec §SC-003]
- [x] CHK016 Are the Console panel, Test Results tab, stored format, exports and MCP excluded? [Scope, Spec §FR-011, §FR-015, §Assumptions]
