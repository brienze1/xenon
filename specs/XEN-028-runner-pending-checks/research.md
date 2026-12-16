# Research: XEN-028

## How to know the checks beforehand

- **Decision**: follow the syntax tree with known values (functions, objects, lists, text).
- **Rationale**: libraries make tests through helpers (`T(name, fn)`) and call each other through
  objects (`t.build(...)`). By-name reachability would list one "Test #1" for all of them.
- **Alternatives**: names from the last run (nothing on a first run, stale after an edit); running the
  script with a fake host (runs user code twice, with side effects).

## Values at which moment

- **Decision**: list at row start and again at each script's start.
- **Rationale**: a folder script often stores the library in the same row, so only the start of the
  evaluating script has the final text. The first listing shows what is known from before.

## Unknown parts

- **Decision**: keep known parts and match by them in order.
- **Rationale**: `campaign ${id} published` reads well as "campaign … published", and the parts
  identify the test when it runs.

## Variables changed in branches and loops

- **Decision**: a variable changed in a branch or a loop becomes unknown.
- **Rationale**: a wrong name is worse than a partly known one.

## Red request lines

- **Decision**: the Runner decides the colour from the entry's response; the stored level stays.
- **Rationale**: the Console panel and its Errors filter rely on the level (XEN-008), and stored runs
  get the fix too.

## Finished rows

- **Decision**: build the steps from each test's script label in the frontend.
- **Rationale**: no change to the stored format, so old runs look the same.
- **Alternatives**: store the live steps (bigger files, old runs differ).
