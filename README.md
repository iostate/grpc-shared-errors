# grpc-shared-errors

Single source of truth for API error codes using **Protocol Buffers**. Run `buf generate` once and get matching **Go** and **TypeScript** types, enums, and gRPC stubs.

This mirrors the pattern used in [make-appointments](https://github.com/iostate/make-appointments) (`error_codes.go`, `error_messages.go`, `APIError`) but replaces hand-maintained duplicates with generated code.

## Layout

```
proto/errors/v1/errors.proto   # ErrorCode enum + AppError message
proto/users/v1/users.proto     # Sample gRPC service
gen/go/                        # Generated Go (do not edit)
gen/ts/                        # Generated TypeScript (do not edit)
internal/grperr/               # Go helper: attach/parse AppError in gRPC status
cmd/server/                    # Demo gRPC server
ts/src/                        # Demo TypeScript client + error parser
```

## How it works

1. Define `ErrorCode` once in protobuf.
2. `buf generate` produces:
   - Go: `errorsv1.ErrorCode_USER_NOT_FOUND`, `AppError` struct, gRPC service interfaces
   - TypeScript: `ErrorCode.USER_NOT_FOUND`, `AppError` interface, `UsersServiceClient`
3. Go handlers return errors with `AppError` packed into gRPC status **details**.
4. TypeScript clients unpack the same `AppError` from the gRPC error.

```mermaid
sequenceDiagram
  participant Proto as errors.proto
  participant Buf as buf generate
  participant Go as Go server
  participant TS as TS client

  Proto->>Buf: ErrorCode enum
  Buf->>Go: errorsv1.ErrorCode_*
  Buf->>TS: ErrorCode.*
  Go->>TS: gRPC error + AppError detail
  TS->>TS: parseGrpcError()
```

## Prerequisites

- [Buf CLI](https://buf.build/docs/installation)
- Go 1.22+
- Node.js 20+

## Quick start

```bash
# 1. Generate code from proto
make generate

# 2. Install TS deps
cd ts && npm install

# 3. Terminal A — start server
make server

# 4. Terminal B — run client demo
make client
```

Or run everything in one shot:

```bash
cd ts && npm install
make demo
```

## Proto: error definitions

```protobuf
enum ErrorCode {
  ERROR_CODE_UNSPECIFIED = 0;
  INVALID_REQUEST_BODY = 1;
  UNAUTHORIZED = 2;
  USER_NOT_FOUND = 10;
  INVALID_EMAIL_OR_PASSWORD = 11;
}

message AppError {
  ErrorCode code = 1;
  string message = 2;
  map<string, string> metadata = 3;
}
```

Add a new code here, run `buf generate`, and both languages pick it up.

## Go: return a typed error

```go
return nil, grperr.New(
    errorsv1.ErrorCode_USER_NOT_FOUND,
    codes.NotFound,
    "", // empty = use default message map
    map[string]string{"user_id": req.GetId()},
)
```

Parse on the server or in middleware:

```go
if appErr, ok := grperr.From(err); ok {
    log.Printf("code=%s message=%s", appErr.GetCode(), appErr.GetMessage())
}
```

## TypeScript: parse a typed error

```typescript
import { parseGrpcError, errorCodeName } from './errors';

try {
  await client.getUser({ id: 'user-999' }, callback);
} catch (err) {
  const parsed = parseGrpcError(err);
  if (parsed) {
    console.log(errorCodeName(parsed.code)); // "USER_NOT_FOUND"
    console.log(parsed.message);             // "user not found"
    console.log(parsed.metadata);            // { user_id: "user-999" }
  }
}
```

## Mapping to REST (make-appointments)

Your REST API can keep the same JSON shape:

```json
{ "code": "USER_NOT_FOUND", "message": "user not found" }
```

Options:

| Approach | Pros |
|----------|------|
| gRPC internally, REST gateway | One proto, two transports |
| Shared proto repo (this example) | Go + TS enums stay synced; REST handlers map `ErrorCode` → HTTP status |
| Buf `protovalidate` | Add validation rules beside error codes in proto |

Generated Go enum names look like `ErrorCode_USER_NOT_FOUND`; map to `"USER_NOT_FOUND"` with `strings.TrimPrefix(code.String(), "ErrorCode_")` or a small helper.

## License

MIT
