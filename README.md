# Dispatch

A small Go service for exploring delivery notifications with [Illuminum](https://illuminum.dev). A scanner submits a parcel ID and the service asks a simulated carrier to send a notification. All data is fictional. The demo uses only the Go standard library and listens on loopback.

Run `go test -race ./...` with Go 1.23 or newer. Start the server with `go run .` and try a parcel in another terminal.

```sh
curl -i -X POST http://127.0.0.1:8080/parcels/RP-42/notify
```

The carrier prints the notification in the server terminal. It never contacts an external service.

## Follow a notification

The scanner receives HTTP 202 and a status URL before the simulated carrier finishes. Poll the URL from the Location header. Repeat the POST to see the same job.

```sh
curl -i http://127.0.0.1:8080/parcels/RP-42/notification
```

One worker takes up to three attempts per parcel. On errors it waits one second, then two seconds. While it retries, later parcels wait. After a third error the job stays failed. The carrier normally succeeds. Run `go test -v -run TestRetryBudget` to exercise failures with a fake carrier and zero delay.

The queue holds 32 waiting jobs. A new parcel gets HTTP 503 and Retry-After when full. A duplicate receives the current state even at capacity. Completed or failed parcels return HTTP 200 on a repeated POST.

## Demo boundaries

The in-memory status map grows with distinct parcel IDs. Restarting loses pending jobs and all duplicate detection. A real carrier could send a notification and lose the response, so retrying could send twice. Production would need persistent jobs, bounded retention and carrier-side idempotency.
