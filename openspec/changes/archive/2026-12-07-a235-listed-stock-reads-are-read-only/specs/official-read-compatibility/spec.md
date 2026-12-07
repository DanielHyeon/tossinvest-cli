## ADDED Requirements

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
