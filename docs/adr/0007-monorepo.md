# 7. Single repository

Date: 2026-09-26. Status: proposed, awaiting confirmation.

## Context

Archcraft spreads its sources over roughly fifty repositories, one per
package. That suits a long-established project with many independent
releases; it makes a young project hard to navigate and hard to build
reproducibly.

## Decision

MoltenArch is one repository with clear top-level folders: `build/`,
`packages/`, `installer/`, `artwork/`, `docs/`. Package sources are
directories, not submodules.

## Consequences

- One clone, one build script, one place for decisions.
- Splitting a package out later is straightforward: its directory already
  has the shape of a standalone repository.
