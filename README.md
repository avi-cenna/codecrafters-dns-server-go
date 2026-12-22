[![progress-banner](https://backend.codecrafters.io/progress/dns-server/512aad15-59c2-46b0-981d-22dd1085dd88)](https://app.codecrafters.io/users/avi-cenna?r=2qF)


This repo is a small forwarding DNS server in Go, built as a learning project through CodeCrafters.

## Features

- Parsing and encoding DNS headers, questions, and answers
- Decoding compressed names, with a hop limit so pointer loops can't hang the server
- Forwarding queries to an upstream resolver over UDP, with a timeout and retries
- Splitting multi-question queries into one upstream query each, then merging the replies
- Without a resolver, every question is answered with a placeholder A record (`8.8.8.8`)

## How it's built

- The wire format is encoded and decoded by hand, using only the standard library.
- The decoder is a small reader with a sticky error flag: any out-of-bounds read marks the message as bad, and that's checked once at the end instead of after every field.
- Testing: unit tests for the codec, placeholder responses, and split/merge logic, plus a black-box smoke test that drives the real binary over UDP.
- Known limits: UDP only, one request at a time, no caching, and authority and additional records are dropped.
- Only A records are fully supported. Records whose data contains a domain name, like CNAME, may come back malformed.

## Running it

```sh
go run ./app --resolver 8.8.8.8:53
dig @127.0.0.1 -p 2053 github.com
```

Run the unit tests with `go test ./...`, the smoke test with `just blackbox-test`, and the test that queries 8.8.8.8 with `go test -tags intg ./app`.

## What I learned

The most challenging part of this project was the bit-level parsing and encoding. I also got a better understanding of how DNS servers and UDP networking work under the hood.

## AI usage

I designed and wrote the server logic by hand. I used Claude for code review and most of the tests.
