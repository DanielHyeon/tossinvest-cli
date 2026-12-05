## ADDED Requirements

### Requirement: Profile comparisons never pool state revisions

The probe's input-profile comparison report and the offline profile evaluator SHALL compute paired current-versus-initial statistics separately for each `state_rev` of the current-profile row. When a ledger holds a single current `state_rev`, the output MUST be byte-identical to the output before this requirement; when it holds more than one, each revision SHALL be reported as its own labelled block and no total across revisions SHALL be reported.

#### Scenario: Two current revisions in one ledger
- **WHEN** a compare ledger holds paired rows whose current rows carry `a128-s3` and `a128-s5`
- **THEN** the report shows one block per revision and no combined total

#### Scenario: One current revision
- **WHEN** every paired current row carries the same `state_rev`
- **THEN** the report bytes equal those produced before this requirement

### Requirement: The legacy ledger path refuses unknown state revisions

`prereg_eval.py` SHALL stop with the ledger path, the offending value and its row count when the legacy ledger contains a J2 row whose `state_rev` is outside the known set (absent, `a128-s2`, `a128-s3`). The outputs of `--window`, `--calibrate-x` and `--d2` on the current ledgers MUST be unchanged.

#### Scenario: A new revision appears in the legacy ledger
- **WHEN** the legacy ledger contains a J2 row with `state_rev` `a128-s5`
- **THEN** the evaluator exits naming the path, the value and the count, and prints no aggregate
