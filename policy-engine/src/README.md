# Source Layout (placeholder)

This directory will contain the policy engine implementation. Suggested structure:
- `lang/` — lexer, parser, AST/IR.
- `planner/` — plan compilation and optimizations.
- `eval/` — evaluator core and built-ins registry.
- `data/` — data provider adapters and caching.
- `runtime/` — library and service entrypoints.

Add code with unit tests alongside each package. Keep public interfaces narrow and documented.
