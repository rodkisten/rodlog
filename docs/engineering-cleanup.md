# Engineering cleanup

The cleanup phase prioritizes correctness, readability and measured performance over new features.

## Engineering standards

- Keep public behavior stable unless a change is explicitly documented.
- Document exported APIs in English using GoDoc conventions. Explain invariants, ownership, complexity and trade-offs rather than restating syntax.
- Prefer standard library primitives and small concrete functions. Introduce interfaces at consumer boundaries only when useful.
- Consolidate duplicated behavior after checking semantic differences.
- Keep benchmarks reproducible; compare allocations and latency before claiming improvements.
- Avoid speculative concurrency, global mutable caches and unbounded input processing.

## Work log

- [x] Establish cleanup standards and roadmap.
- [ ] Establish a green build baseline and check formatting, vet and race tests.
- [ ] Inventory parsers, diagnostic classification, rendering and matching duplication.
- [ ] Consolidate matching normalization and reusable scratch storage with equivalence tests.
- [ ] Profile incremental stderr collection and remove repeated classification.
- [ ] Separate diagnostic rule data from evaluation where useful.
- [ ] Review package boundaries and exported API documentation.
- [ ] Add fuzz tests for untrusted terminal input and parser boundaries.
- [ ] Document architecture, profiling workflow and contribution guidelines.

## Verification

```sh
go test ./...
go vet ./...
go test -race ./...
go test ./matching -run '^$' -bench . -benchmem -count=5
```

Record the Go version, platform and commit when comparing benchmark results. Use CPU and heap profiles to identify actual hotspots. Do not treat a committed test as a passing test.
