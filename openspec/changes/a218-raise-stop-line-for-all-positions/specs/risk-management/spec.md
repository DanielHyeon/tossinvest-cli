## MODIFIED Requirements

### Requirement: Admitted protection floor recovery preserves concurrent protection
For a verified same-generation admission, recovery SHALL preserve a tighter existing baseline and historical initial risk provenance. Raising a weaker baseline SHALL first persist a compatible evaluated snapshot without cancelling or submitting orders, using an explicit floor-reconciliation suppression reason. When the observation is already below the stored baseline, the floor SHALL NOT be applied in that cycle, so the existing protection is judged and armed without suppression. The next real observation SHALL use the durable floor through the existing order path. Before selecting a recovery snapshot, the same journal transaction SHALL compare the observed effective snapshot ID, baseline, high-water, level/rung, current quantity, taken ratio and pending proposal fields, retaining existing lifecycle and generation checks. A stale or incompatible candidate SHALL leave existing protection unchanged rather than quarantine it.

#### Scenario: Initial snapshot is absent and another writer advances state
- **WHEN** a floor candidate was evaluated before a concurrent writer changes watermark, quantity or pending proposal while the effective snapshot ID remains empty
- **THEN** its state comparison fails before recovery selection, no order is cancelled or submitted, and the newer protection remains intact for the next observation

#### Scenario: Breached floor survives restart
- **WHEN** a floor-reconciliation snapshot is committed while price breaches the admitted stop and the process restarts before another observation
- **THEN** existing protection and pending orders remain preserved, the next real observation uses the durable floor without repeated floor suppression, and any resulting order retains authoritative sellable limits

#### Scenario: Foreign generation cannot recover from an old admission
- **WHEN** the position generation differs from the verified admission projection
- **THEN** that admission is not returned as a usable seed or floor for the foreign position, while already-existing protection remains available

#### Scenario: Stored stop already breached
- **WHEN** an admitted floor would raise the baseline in a cycle whose observation is already below the stored baseline, with or without a pending proposal
- **THEN** that cycle is judged without the floor and the protective proposal is armed in the same cycle
