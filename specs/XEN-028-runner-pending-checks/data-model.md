# Data model: XEN-028

One optional stored field is added: a console line of a run keeps `status`, the answer's status code (0: no
response). Runs stored before it have none. Exports and MCP leave it out.

## KnownText (value object)

Ordered known parts; between two consecutive parts something is unknown.

| Text | Parts | Label |
|---|---|---|
| `ready` | `ready` | `ready` |
| `campaign ${x} ready` | `campaign `, ` ready` | `campaign … ready` |
| unknown | empty, empty | none (numbered) |

- `IsExact`: one part. `IsNamed`: some part has a letter or a digit.
- `Fits(text)`: the text starts with the first part, ends with the last and has the others between, in order.
- `Join(other)` concatenates; consecutive unknown parts become one.

## ScannedCall

`Kind`, `Text` (a test's name, or a request's method, a space and its URL; unknown when the URL is).

## RunCheck

`Kind`, `State`, `Label`, `Text`, `Error`, `Expected`. States and events are those of XEN-026.
