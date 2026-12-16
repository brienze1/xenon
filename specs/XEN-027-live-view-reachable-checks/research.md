# Research

## Reachability by name, not scope analysis

- **Decision**: a worklist keyed by function name, started from the top level.
- **Rationale**: scripts are short. Matching by last name covers declarations, variables, object
  methods and library objects returned from a function. A wrong guess is cheap both ways: an unlisted
  check is appended when it runs, and an over-listed one ends as Not run inside the folded line.
- **Alternatives**: full scope resolution (much more code for the same visible result); listing only
  top-level calls (loses `main()`-style scripts); hiding Not run checks altogether (hides a real
  signal and still shows them as Waiting before).

## Calls listed twice

- **Finding**: goja's `FunctionLiteral`, `ArrowFunctionLiteral` and `Program` hold `DeclarationList`,
  whose bindings are the same nodes as in the body. The reflective walk visits both, so a call in a
  `var` initializer is found twice.
- **Decision**: walk parameters and body only.

## Keeping the line in view

- **Decision**: set the area's `scrollTop` from the line's and area's client rectangles.
- **Rationale**: `scrollIntoView` also scrolls ancestors, which would move the results list (FR-006).
- **Alternatives**: `scrollIntoView({ block: 'nearest' })`, rejected for that reason.
