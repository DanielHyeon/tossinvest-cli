## ADDED Requirements

### Requirement: Sampling ranking is selectable and named in the selection rule

The shadow probe SHALL sample its judgment pool from the official ranking named by an explicit option that accepts only MARKET_TRADING_AMOUNT and TOP_GAINERS, defaulting to MARKET_TRADING_AMOUNT. With the default, the ranking request, ledger rows and selection rule identifier MUST be identical to those produced before this requirement. With TOP_GAINERS, the selection rule identifier MUST differ from every default identifier so the two populations are never pooled.

#### Scenario: Default run is unchanged
- **WHEN** the probe runs without the ranking option with top 10 and pool 45
- **THEN** it requests MARKET_TRADING_AMOUNT and writes selection rule jev_screen10_of_random45_of_top100_le_order_cap

#### Scenario: Gainers run is a separate lot
- **WHEN** the probe runs with ranking TOP_GAINERS, top 10 and pool 45
- **THEN** it requests TOP_GAINERS, records ranking_type TOP_GAINERS in each input state and writes selection rule jev_screen10_of_random45_of_gainers100_le_order_cap

#### Scenario: Gainers run uses a duration the official ranking accepts
- **WHEN** the probe runs with ranking TOP_GAINERS
- **THEN** it requests duration 1d, never realtime, while the default ranking keeps duration realtime

#### Scenario: Gainers run without an explicit ledger path is refused
- **WHEN** the probe runs with ranking TOP_GAINERS and no explicit output path
- **THEN** the probe refuses to start and sends no request

#### Scenario: Unknown ranking is refused
- **WHEN** the ranking option is TOP_LOSERS, top_gainers or empty
- **THEN** the probe refuses to start and sends no request

### Requirement: Exploration samples are not judged

A sample collected to explore a new sampling ranking SHALL be reported once as exploratory with its limits stated first, and MUST NOT be used as evidence in any preregistered verdict.

#### Scenario: Exploration report
- **WHEN** the five-session US gainers exploration ends
- **THEN** one report lists counts, payoff statistics and missing-bar counts for the predeclared conditions, labels any other cut as post hoc, and gives no PASS or FAIL
