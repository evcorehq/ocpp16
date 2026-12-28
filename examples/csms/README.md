# csms

```sh
go install github.com/evcorehq/ocpp16/examples/csms@latest
```

Command csms is a whole Central System for OCPP 1.6 in one process, without a
database. It accepts each Charge Point and each idTag.

Copy it to start your own: put your business answers in decider.go, and replace
memstore with a store that keeps its data. It checks no password and has no TLS,
so do not open it to the internet as it is.

```text
go run github.com/evcorehq/ocpp16/examples/csms@latest
```

Then connect a Charge Point to ws://localhost:9000/CS001. The subprotocol is
ocpp1.6. The flag -listen changes the address.

This package is part of [`ocpp16`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
