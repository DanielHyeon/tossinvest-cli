## ADDED Requirements

### Requirement: Prior daily bars exclude the current session's bar

The a128 shadow probe SHALL build daily-context features (prior-bar returns, 20-day high/low, average volume, and an index's prior close) only from bars stamped before 00:00 of the current session date in the market's local time zone (KR: Asia/Seoul, US: America/New_York). A bar of the current session date MUST NOT be used as a prior bar.

#### Scenario: Today's partial daily bar is stamped at local midnight
- **WHEN** the daily bars include a bar stamped 00:00 local time on the current session date and the observation is after the open
- **THEN** that bar is excluded, `last_prior_bar_at` is the previous trading day's bar, and prior-bar counts exclude it

#### Scenario: Previous trading day falls before a weekend
- **WHEN** the session is on Monday and the latest earlier bar is Friday's
- **THEN** Friday's bar is the last prior bar

#### Scenario: An index's daily bars include today's bar
- **WHEN** an index's daily bars include a bar of the current session date
- **THEN** the prior close is the previous trading day's bar close, and `change_today_pct` is measured against that close

### Requirement: A changed daily boundary is recorded as a new state revision

When the daily-bar boundary definition changes, the probe SHALL record a different `state_rev` on every judgment row so that rows built under different definitions are never pooled in one lot.

#### Scenario: Rows from the new definition are written
- **WHEN** the probe writes a judgment row with the new boundary
- **THEN** the row's `state_rev` differs from the value used before this change
