# Changelog

## Unreleased

### Breaking
- Monetary response fields (`Cost`, `TotalCost`, `CreditLeft`) are now `json.Number` instead of
  `float64`, preserving the exact decimal text. Use `.String()` or `.Float64()`.
- `UserTemplate.Parameters` now keeps unrecognized parameter types instead of
  dropping them.

### Fixed
- A success response that is missing a required field, or has a field of the wrong type or an invalid
  timestamp, now returns a `*TransportError` naming every missing field instead of decoding the
  field as a zero value. Nullable fields (`local_id`, `send_time`, `delivery_time`, `expiry_date`,
  `description`, `company_name`, `email`, `phone`, and the `message_id` of bulk, P2P and cancel
  items) may still be null or absent.
- A 2xx response with `"status":"error"` and no error object returns a `*TransportError` instead of
  an `*APIError` with code -1. An error object without both `code` and `name` is not treated as an
  error envelope.
- `NewClient` rejects an API key containing CR or LF, and a base URL with a query or fragment.
- `UploadFile` rejects CR, LF and NUL in `fileName` and `contentType`, which could inject a multipart
  header.
- Cancellation validates its IDs through the same single path as status lookups.
- Status lookups send ids joined by literal commas, and a GET whose path and query pass 8,000
  characters returns a `*ValidationError` instead of reaching the gateway's HTML 414.
- `webhooks.Verify` and `VerifyWithKey` reject an empty signing key. Previously an empty secret
  accepted a signature made with an empty key.
- A template number parameter that is NaN or infinite returns a `*ValidationError` instead of an
  encoding failure.

### Added
- `make fuzz` and native fuzz targets for response decoding, timestamps and webhook verification.
- CI tests Go 1.22, 1.27 and the latest stable release on their own toolchains.
- `MaxMessengerFileBytes`; `UploadFile` rejects content above 15 MiB before sending the request.
- Response bodies are read through a 16 MiB cap.
- The default HTTP client keeps up to 100 idle connections per host.
- `make lint` runs a pinned golangci-lint (v2.15.0) with no separate install and no Go toolchain pin.
