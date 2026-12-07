# official-read-compatibility Specification

## Purpose
TBD - created by archiving change a143-official-read-compatibility. Update Purpose after archive.

## Requirements

### Requirement: General chart ordering is chronological

General official charts SHALL expose oldest-to-newest candle order from newest-first wire responses without changing candle timestamps or values.

#### Scenario: Multiple candles
- **WHEN** a general chart receives three descending-time candles
- **THEN** returned chart is ascending-time with latest candle last and unchanged timestamp/price/volume values

#### Scenario: Empty or singleton chart
- **WHEN** a valid general response has zero or one candle
- **THEN** adaptation succeeds without inventing or dropping data

### Requirement: Strict engine candle contracts are preserved

Strict candle readers SHALL preserve newest-first raw pages and close-time cursors. Existing officialbars close-to-open conversion SHALL remain unchanged. Domestic strict read lexical validation SHALL accept six ASCII uppercase alphanumeric characters while preserving market selection, exact request-symbol propagation and existing data validation. It MUST NOT invent response symbol identity verification absent from the wire contract. No strategy universe or order permission SHALL change.

#### Scenario: Domestic alphanumeric code
- **WHEN** a valid domestic read requests 0101N0 and receives matching valid data
- **THEN** lexical validation accepts it and existing content validations still run

#### Scenario: Invalid code or normalization attempt
- **WHEN** a request has invalid length, non-ASCII, punctuation, lowercase or surrounding whitespace
- **THEN** strict lexical refusal remains effective without silently normalizing the symbol

#### Scenario: Request symbol propagation
- **WHEN** a valid symbol is used for a strict read
- **THEN** its exact value is used in the request and returned Page.Symbol without claiming independent broker-response identity attestation

#### Scenario: Strict multi-page candles
- **WHEN** strict domestic or US pages contain newest-first close-time candles
- **THEN** raw order, cursor progression and officialbars open-time conversion remain unchanged

### Requirement: Public API baseline is reproducible

Repository documentation SHALL contain official REST and AsyncAPI snapshots with verified version, source URL, retrieval date and reproducible canonical hash metadata using exact jq -S . output bytes including trailing newline. Existing monitoring configuration SHALL remain unchanged.

#### Scenario: Public snapshot refresh
- **WHEN** current public contracts are retrieved
- **THEN** recorded versions, counts and hashes match saved JSON and the REST metadata remains compatible with its existing monitor

#### Scenario: Scope claims
- **WHEN** the compatibility receipt is produced
- **THEN** it distinguishes stored AsyncAPI evidence from unimplemented WebSocket clients or automated AsyncAPI monitoring

### Requirement: General price reads preserve the broker data timestamp

The general official price adapter SHALL preserve the `timestamp` of each `/api/v1/prices` row verbatim, as a separate raw broker data time string on the domain quote, without decoding it and without adding any branch that can drop a row or return an error because of that field. The adapter MUST NOT replace, shift or derive the existing received time (`FetchedAt`) from the broker data time. A null or absent `timestamp` SHALL leave the broker data time empty and MUST NOT be filled from a local clock; a malformed `timestamp` SHALL be preserved as received. The domain quote's JSON form SHALL omit the broker data time when it is empty, so that quotes from producers that do not set it serialise byte-for-byte as before. No additional request, retry or rate-budget cost SHALL be introduced.

#### Scenario: Both markets carry a KST offset
- **WHEN** a KR row carries `2026-08-27T19:59:59.000+09:00` and a US row carries `2026-08-28T05:28:30.000+09:00`
- **THEN** each quote's broker data time is that string unchanged and its received time is unchanged

#### Scenario: Missing or malformed timestamp
- **WHEN** a row has a null, absent, empty or malformed `timestamp`
- **THEN** adaptation succeeds with the row kept, the broker data time is empty (null, absent, empty) or the received text (malformed), and the received time is still set

#### Scenario: Quotes without a broker data time serialise as before
- **WHEN** a quote produced by the WTS quote reader or the official stock-metadata adapter is written as JSON
- **THEN** the output contains no broker data time key and is byte-identical to the output before this change

#### Scenario: No new broker call
- **WHEN** a batch of symbols is read
- **THEN** exactly one `/api/v1/prices` request is made, as before

### Requirement: KR alphanumeric symbol compatibility covers strict reads but not order policy

The minute-candle reader and both strict quote readers SHALL accept KR symbols of exactly six ASCII uppercase alphanumeric characters through one shared lexical predicate. Other forms MUST be refused before any request and MUST NOT be normalized. Order intent normalization, including its numeric-only KR market inference, and the a087 executable order probe policy MUST remain unchanged. No order path, strategy universe or order permission SHALL change.

#### Scenario: Same alphanumeric input reaches every strict reader
- **WHEN** KR 0101N0 is passed to the minute reader and each strict quote reader using offline fixtures
- **THEN** each reader sends exactly one request carrying symbol=0101N0 or symbols=0101N0 and returns that exact symbol

#### Scenario: Invalid KR forms are still refused with zero requests
- **WHEN** KR 0101n0, " 0101N0", 0101N, 0101N00 or 0101-0 is passed to each strict quote reader
- **THEN** each returns its symbol refusal and the server receives zero requests

#### Scenario: Numeric KR and US symbols are unchanged
- **WHEN** KR 005930 and US AAPL are passed to each strict quote reader
- **THEN** request query, returned symbol and currency are the same as before this change

#### Scenario: Order policy is not widened
- **WHEN** order intent market inference is evaluated with KR 0101N0 and the a087 probe tests run with their existing numeric inputs
- **THEN** market inference still returns us for 0101N0 and kr only for six digits, and the a087 symbol policy, request body and execution guards are untouched by this change

#### Scenario: Updated published symbol wording
- **WHEN** the a087 request-schema test reads the refreshed snapshot
- **THEN** it recognizes the current published description while its existing numeric-only production inputs, request body and execution guards remain unchanged

### Requirement: Listed-stock universe reads are read-only

The official client SHALL offer a listed-stock read (`GET /api/v1/stocks/all`) and a stock-detail read (`GET /api/v1/stocks`) that return broker rows verbatim. Each read MUST issue only GET requests to its own path, MUST NOT send an account header or a request body, and MUST NOT write order or journal state, or client state beyond what every existing GET records (token cache, rate budget). A row missing a required field SHALL fail the whole read, except shares outstanding (next requirement).

#### Scenario: Listed stocks of one market
- **WHEN** the listed-stock read is called with market `KOSPI`, security type `STOCK` and common-share `true`
- **THEN** exactly one `GET /api/v1/stocks/all?commonShare=true&market=KOSPI&securityType=STOCK` is sent and the rows are returned in broker order with every field unchanged

#### Scenario: Market is required
- **WHEN** the listed-stock read is called with an empty market
- **THEN** an error is returned and no request is sent

#### Scenario: Stock details carry shares outstanding verbatim
- **WHEN** the stock-detail read is called for `005930,AAPL`
- **THEN** exactly one `GET /api/v1/stocks?symbols=005930%2CAAPL` is sent and each row's `sharesOutstanding` is the broker's decimal text unchanged and not marked missing

#### Scenario: Symbol batch bounds
- **WHEN** the stock-detail read is called with zero symbols, more than 200 symbols, or a symbol outside `[A-Za-z0-9.-]+`
- **THEN** an error is returned and no request is sent

#### Scenario: A row without a required field
- **WHEN** a listed-stock row has no `isCommonShare` key, or a stock-detail row has no `market` key
- **THEN** the read returns an error naming the field and returns no rows

#### Scenario: A null result is not an empty list
- **WHEN** the broker answers `{"result":null}` to either read
- **THEN** the read returns an error, while `{"result":[]}` returns zero rows without error

#### Scenario: Nothing but GET leaves the client
- **WHEN** either read runs against a recording server, including a 401 that forces a token refresh
- **THEN** every `/api/` request is a GET to that read's path with an empty body and no `X-Tossinvest-Account` header

#### Scenario: Existing stock metadata output is unchanged
- **WHEN** the existing stock-metadata read (`Stocks`) is written as JSON after this change
- **THEN** the output is byte-identical to the output before this change

### Requirement: Missing shares outstanding is marked, never zero-filled

A stock-detail row whose `sharesOutstanding` is absent, null, empty, zero, or not a positive decimal SHALL be returned marked as missing with the broker's text unchanged. The reader MUST NOT replace it with zero and MUST NOT fail the other rows of the batch.

#### Scenario: Missing or zero shares outstanding is marked, not zero-filled
- **WHEN** a stock-detail response holds one row with `sharesOutstanding` `"5969782550"`, one without the key, one with `null`, and one with `"0"`
- **THEN** all four rows are returned, only the first is not marked missing, the rows without a value carry empty text, the `"0"` row keeps the text `"0"` and is marked missing, and no row's text was invented by the reader

#### Scenario: Only a positive decimal counts as a value
- **WHEN** rows carry `sharesOutstanding` of `"0.0"`, `"000"`, `"-5"`, `"1e5"`, `" 5"` and `"abc"`
- **THEN** every one of them is marked missing with its text unchanged, while `"1"`, `"0.5"` and `"10"` are not marked missing
