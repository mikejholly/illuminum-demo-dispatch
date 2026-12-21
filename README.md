# Dispatch

A small Go service for exploring delivery notifications with [Illuminum](https://illuminum.dev). A scanner submits a parcel ID and the service asks a simulated carrier to send a notification. All data is fictional. The demo uses only the Go standard library and listens on loopback.

Run `go test -race ./...` with Go 1.23 or newer. Start the server with `go run .` and try a parcel in another terminal.

```sh
curl -i -X POST http://127.0.0.1:8080/parcels/RP-42/notify
```

The carrier prints the notification in the server terminal. It never contacts an external service.
