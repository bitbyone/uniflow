# Working on uniflow

Read `docs/architecture.md` before changing code. It is short, and its
rules are enforced by `internal/archtest`. Conventions are in
`docs/guidelines.md`.

- Put behaviour in the module that owns it (see the module table). If no
  module fits, stop and propose an ADR. Do not stretch a module to fit.
- A change to the architecture (modules, the protocol, agent tools, thread
  states) updates `docs/architecture.md` and adds an ADR in the same change.
- Before finishing, run `make check`.
- Docs and code comments are in English.
