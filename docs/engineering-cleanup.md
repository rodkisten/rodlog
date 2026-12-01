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
- [x] Establish a green build baseline with tests, vet and race tests (reported by maintainer); formatting audit remains pending.
- [ ] Inventory parsers, diagnostic classification, rendering and matching duplication.
- [ ] Consolidate matching normalization and reusable scratch storage with equivalence tests.
- [ ] Profile incremental stderr collection and remove repeated classification.
- [ ] Separate diagnostic rule data from evaluation where useful.
- [ ] Review package boundaries and exported API documentation.
- [ ] Add fuzz tests for untrusted terminal input and parser boundaries.
- [ ] Document architecture, profiling workflow and contribution guidelines.

## Published implementation (validation pending)

- [x] Normalize matching queries once and reuse distance scratch storage.
- [x] Centralize diagnostic classification and deduplication.
- [x] Scan stderr in chunks and defer fallback classification.
- [x] Replace shifting stderr suffix with a circular buffer.
- [x] Separate stderr capture components into cohesive files.
- [x] Add fuzz targets for suffix correctness and chunk invariance.
- [x] Run initial stderr fuzz campaigns: tail 5,227 executions; collector 1,986 executions; both PASS, reported by maintainer on 2026-12-01.
- [ ] Investigate fuzz throughput stalls, record benchmark comparisons and confirm CI.
- [x] Add matching scratch equivalence and distance property fuzz target.
- [ ] Execute matching fuzz campaign and add parser fuzz targets.

## Verification

```sh
go test ./...
go vet ./...
go test -race ./...
go test ./cmd/rodlog -run '^$' -fuzz '^FuzzStderrTail$' -fuzztime=30s -parallel=2
go test ./cmd/rodlog -run '^$' -fuzz '^FuzzStderrCollector$' -fuzztime=30s -parallel=2
go test ./matching -run '^$' -fuzz '^FuzzDistanceScratch$' -fuzztime=30s -parallel=2
go test ./matching -run '^$' -bench . -benchmem -count=5
```

Record the Go version, platform and commit when comparing benchmark results. Use CPU and heap profiles to identify actual hotspots. Do not treat a committed test as a passing test.
