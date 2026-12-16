# Data Model

No entity, DTO, model or stored file changes. `ScriptScan.Calls` keeps its shape and source order, and
holds only reachable calls. `RunRowLive`, `RunRowStep` and `RunCheck` keep their fields and states.

UI-only state: whether the area follows, and which steps have their Not run line open. Neither is stored.
